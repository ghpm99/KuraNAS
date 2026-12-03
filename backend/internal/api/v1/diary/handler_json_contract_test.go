package diary

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"nas-go/api/pkg/utils"

	"github.com/gin-gonic/gin"
)

var diaryItemEndedShape = map[string]string{
	"id":          "number",
	"name":        "string",
	"description": "string",
	"start_time":  "string",
	"end_time":    "object",
	"ended_at":    "string",
	"duration":    "number",
}

var diaryItemRunningShape = map[string]string{
	"id":          "number",
	"name":        "string",
	"description": "string",
	"start_time":  "string",
	"end_time":    "object",
	"ended_at":    "null",
	"duration":    "number",
}

var diaryLegacyEndTimeShape = map[string]string{"Value": "string", "HasValue": "boolean"}

var diarySummaryShape = map[string]string{
	"date":                     "string",
	"total_activities":         "number",
	"total_time_spent_seconds": "number",
	"activities":               "array",
	"longest_activity":         "object",
}

var diaryEmptySummaryShape = map[string]string{
	"date":                     "string",
	"total_activities":         "number",
	"total_time_spent_seconds": "number",
	"activities":               "array",
}

var diarySummaryActivityShape = map[string]string{"name": "string", "duration_seconds": "number", "occurrences": "number"}

var diaryLongestActivityShape = map[string]string{"name": "string", "duration_seconds": "number", "duration_formatted": "string"}

func contractActivity(activityID int, isRunning bool) DiaryDto {
	startTime := time.Date(2026, 12, 3, 9, 0, 0, 0, time.UTC)
	activityModel := DiaryModel{ID: activityID, Name: "Estudo", Description: "Go", StartTime: startTime}
	if !isRunning {
		activityModel.EndTime = sql.NullTime{Time: startTime.Add(time.Hour), Valid: true}
	}
	activity, _ := activityModel.ToDto()
	activity.CalculateDuration()
	return activity
}

type populatedDiaryService struct {
	diaryHandlerServiceMock
	isDayEmpty bool
}

func (populatedDiaryService) GetDiary(DiaryFilter, int, int) (utils.PaginationResponse[DiaryDto], error) {
	return utils.PaginationResponse[DiaryDto]{
		Items:      []DiaryDto{contractActivity(2, true), contractActivity(1, false)},
		Pagination: utils.Pagination{Page: 1, PageSize: 20},
	}, nil
}

func (service populatedDiaryService) GetSummary(day time.Time) (DiarySummary, error) {
	if service.isDayEmpty {
		return DiarySummary{Date: day, Activities: []ActivityTimeSpent{}}, nil
	}
	return DiarySummary{
		Date:                  day,
		TotalActivities:       2,
		TotalTimeSpentSeconds: 5400,
		Activities:            []ActivityTimeSpent{{Name: "Estudo", DurationSeconds: 5400, Occurrences: 2}},
		LongestActivity:       &LongestActivity{Name: "Estudo", DurationSeconds: 3600},
	}, nil
}

func (populatedDiaryService) StopRunningActivity() (DiaryDto, error) {
	return contractActivity(2, false), nil
}

func (populatedDiaryService) EditActivity(activityID int, edition ActivityEdition) (DiaryDto, error) {
	return contractActivity(activityID, edition.EndedAt == nil), nil
}

func diaryJSONTypeName(value any) string {
	switch value.(type) {
	case nil:
		return "null"
	case float64:
		return "number"
	case string:
		return "string"
	case bool:
		return "boolean"
	case []any:
		return "array"
	case map[string]any:
		return "object"
	}
	return "unknown"
}

func assertDiaryObjectShape(t *testing.T, label string, object map[string]any, expectedShape map[string]string) {
	t.Helper()
	actualShape := map[string]string{}
	for key, value := range object {
		actualShape[key] = diaryJSONTypeName(value)
	}
	if !reflect.DeepEqual(actualShape, expectedShape) {
		t.Fatalf("%s shape mismatch:\n got  %v\n want %v", label, actualShape, expectedShape)
	}
}

func requestDiaryContract(t *testing.T, service ServiceInterface, method string, path string, body string) map[string]any {
	t.Helper()
	gin.SetMode(gin.TestMode)
	handler := NewHandler(service, &diaryLoggerMock{})
	router := gin.New()
	router.GET("/diary/", handler.GetDiaryHandler)
	router.GET("/diary/summary", handler.GetSummaryHandler)
	router.GET("/diary/names", handler.GetRecentActivityNamesHandler)
	router.POST("/diary/stop", handler.StopDiaryHandler)
	router.PUT("/diary/:id", handler.UpdateDiaryHandler)
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("%s %s: expected 200, got %d body=%s", method, path, recorder.Code, recorder.Body.String())
	}
	var decodedBody map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &decodedBody); err != nil {
		t.Fatalf("decode %s: %v", path, err)
	}
	return decodedBody
}

func TestDiaryListContractFields(t *testing.T) {
	envelope := requestDiaryContract(t, &populatedDiaryService{}, http.MethodGet, "/diary/?page=1", "")

	assertDiaryObjectShape(t, "list envelope", envelope, map[string]string{"items": "array", "pagination": "object"})
	listedItems := envelope["items"].([]any)
	runningItem := listedItems[0].(map[string]any)
	endedItem := listedItems[1].(map[string]any)
	assertDiaryObjectShape(t, "running item", runningItem, diaryItemRunningShape)
	assertDiaryObjectShape(t, "ended item", endedItem, diaryItemEndedShape)
	assertDiaryObjectShape(t, "legacy end_time", endedItem["end_time"].(map[string]any), diaryLegacyEndTimeShape)
}

func TestDiarySummaryContractFields(t *testing.T) {
	summary := requestDiaryContract(t, &populatedDiaryService{}, http.MethodGet, "/diary/summary?date=2026-12-03", "")

	assertDiaryObjectShape(t, "summary", summary, diarySummaryShape)
	assertDiaryObjectShape(t, "summary activity", summary["activities"].([]any)[0].(map[string]any), diarySummaryActivityShape)
	assertDiaryObjectShape(t, "longest activity", summary["longest_activity"].(map[string]any), diaryLongestActivityShape)
}

func TestDiaryEmptyDaySummaryContractFields(t *testing.T) {
	summary := requestDiaryContract(t, &populatedDiaryService{isDayEmpty: true}, http.MethodGet, "/diary/summary", "")

	assertDiaryObjectShape(t, "empty summary", summary, diaryEmptySummaryShape)
	if len(summary["activities"].([]any)) != 0 {
		t.Fatalf("expected an empty activities array, got %v", summary["activities"])
	}
}

func TestDiaryNamesContractFields(t *testing.T) {
	names := requestDiaryContract(t, &populatedDiaryService{}, http.MethodGet, "/diary/names?q=e", "")

	assertDiaryObjectShape(t, "names", names, map[string]string{"names": "array"})
}

func TestDiaryStopAndEditAnswerTheItemFields(t *testing.T) {
	stoppedItem := requestDiaryContract(t, &populatedDiaryService{}, http.MethodPost, "/diary/stop", "")
	assertDiaryObjectShape(t, "stopped item", stoppedItem, diaryItemEndedShape)

	editedItem := requestDiaryContract(t, &populatedDiaryService{}, http.MethodPut, "/diary/4",
		`{"name":"Estudo","description":"Go","start_time":"2026-12-03T09:00:00-03:00","ended_at":"2026-12-03T10:00:00-03:00"}`)
	assertDiaryObjectShape(t, "edited item", editedItem, diaryItemEndedShape)
}

type diaryCreateDecodingMock struct {
	diaryHandlerServiceMock
	receivedActivity DiaryDto
}

func (m *diaryCreateDecodingMock) CreateDiary(diaryDto DiaryDto) (DiaryDto, error) {
	m.receivedActivity = diaryDto
	return diaryDto, nil
}

func TestCreateDiaryHandlerDecodesTheClientPayload(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := &diaryCreateDecodingMock{}
	router := gin.New()
	router.POST("/diary/", NewHandler(service, &diaryLoggerMock{}).CreateDiaryHandler)
	request := httptest.NewRequest(http.MethodPost, "/diary/", strings.NewReader(`{"name":"Estudo","description":"Capítulo 3"}`))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", recorder.Code, recorder.Body.String())
	}
	if service.receivedActivity.Name != "Estudo" || service.receivedActivity.Description != "Capítulo 3" {
		t.Fatalf("handler decoded %+v", service.receivedActivity)
	}
}
