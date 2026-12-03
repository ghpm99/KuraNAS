package diary

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"nas-go/api/pkg/logger"
	"nas-go/api/pkg/utils"

	"github.com/gin-gonic/gin"
)

type diaryHandlerServiceMock struct{}

func (m *diaryHandlerServiceMock) CreateDiary(diaryDto DiaryDto) (DiaryDto, error) {
	diaryDto.ID = 1
	return diaryDto, nil
}
func (m *diaryHandlerServiceMock) GetDiary(filter DiaryFilter, page int, pageSize int) (utils.PaginationResponse[DiaryDto], error) {
	return utils.PaginationResponse[DiaryDto]{Items: []DiaryDto{{ID: 1, Name: "d"}}}, nil
}
func (m *diaryHandlerServiceMock) EditActivity(activityID int, edition ActivityEdition) (DiaryDto, error) {
	return DiaryDto{ID: activityID, Name: edition.Name}, nil
}
func (m *diaryHandlerServiceMock) RenameActivity(activityID int, name string) (DiaryDto, error) {
	return DiaryDto{ID: activityID, Name: name}, nil
}
func (m *diaryHandlerServiceMock) GetSummary(day time.Time) (DiarySummary, error) {
	return DiarySummary{Date: day, TotalActivities: 1}, nil
}
func (m *diaryHandlerServiceMock) DuplicateDiary(id int) (DiaryDto, error) {
	return DiaryDto{ID: id, Name: "copy"}, nil
}
func (m *diaryHandlerServiceMock) GetRecentActivityNames(searchText string) (ActivityNames, error) {
	return ActivityNames{Names: []string{"Estudo"}}, nil
}
func (m *diaryHandlerServiceMock) DeleteActivity(activityID int) error {
	return nil
}
func (m *diaryHandlerServiceMock) StopRunningActivity() (DiaryDto, error) {
	return DiaryDto{ID: 3, Name: "stopped"}, nil
}

type diaryHandlerErrServiceMock struct {
	diaryHandlerServiceMock
}

func (m *diaryHandlerErrServiceMock) CreateDiary(diaryDto DiaryDto) (DiaryDto, error) {
	return DiaryDto{}, errors.New("create failed")
}
func (m *diaryHandlerErrServiceMock) GetDiary(filter DiaryFilter, page int, pageSize int) (utils.PaginationResponse[DiaryDto], error) {
	return utils.PaginationResponse[DiaryDto]{}, errors.New("get failed")
}
func (m *diaryHandlerErrServiceMock) EditActivity(activityID int, edition ActivityEdition) (DiaryDto, error) {
	return DiaryDto{}, errors.New("edit failed")
}
func (m *diaryHandlerErrServiceMock) RenameActivity(activityID int, name string) (DiaryDto, error) {
	if name == "missing" {
		return DiaryDto{}, ErrDiaryNotFound
	}
	return DiaryDto{}, errors.New("rename failed")
}
func (m *diaryHandlerErrServiceMock) GetSummary(day time.Time) (DiarySummary, error) {
	return DiarySummary{}, errors.New("summary failed")
}
func (m *diaryHandlerErrServiceMock) DuplicateDiary(id int) (DiaryDto, error) {
	return DiaryDto{}, errors.New("duplicate failed")
}
func (m *diaryHandlerErrServiceMock) GetRecentActivityNames(searchText string) (ActivityNames, error) {
	return ActivityNames{}, errors.New("names failed")
}
func (m *diaryHandlerErrServiceMock) DeleteActivity(activityID int) error {
	return errors.New("delete failed")
}
func (m *diaryHandlerErrServiceMock) StopRunningActivity() (DiaryDto, error) {
	return DiaryDto{}, errors.New("stop failed")
}

type diaryLoggerMock struct{ logger.LoggerServiceInterface }

func (m *diaryLoggerMock) CreateLog(log logger.LoggerModel, object interface{}) (logger.LoggerModel, error) {
	return logger.LoggerModel{}, nil
}
func (m *diaryLoggerMock) CompleteWithSuccessLog(log logger.LoggerModel) error { return nil }
func (m *diaryLoggerMock) CompleteWithErrorLog(log logger.LoggerModel, err error) error {
	return nil
}

type diaryDuplicateCapturingMock struct {
	diaryHandlerServiceMock
	capturedID int
}

func (m *diaryDuplicateCapturingMock) DuplicateDiary(id int) (DiaryDto, error) {
	m.capturedID = id
	return DiaryDto{ID: id, Name: "copy"}, nil
}

// TestDuplicateDiaryHandlerDecodesPayload pins the request seam: the frontend
// sends {"id": n} to POST /diary/copy; this proves the handler decodes it into
// DiaryId.ID (json:"id") and forwards it. Guards the casing alignment fixed in
// service/activityDiary.ts (it used to send {"ID": n}, working only via Go's
// case-insensitive JSON matching).
func TestDuplicateDiaryHandlerDecodesPayload(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := &diaryDuplicateCapturingMock{}
	handler := NewHandler(service, &diaryLoggerMock{})
	router := gin.New()
	router.POST("/diary/copy", handler.DuplicateDiaryHandler)

	req := httptest.NewRequest(http.MethodPost, "/diary/copy", strings.NewReader(`{"id":7}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	if service.capturedID != 7 {
		t.Fatalf("handler decoded id into %d, want 7", service.capturedID)
	}
}

func TestDiaryHandlerEndpoints(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := NewHandler(&diaryHandlerServiceMock{}, &diaryLoggerMock{})
	router := gin.New()

	router.POST("/diary", handler.CreateDiaryHandler)
	router.POST("/diary/copy", handler.DuplicateDiaryHandler)
	router.GET("/diary", handler.GetDiaryHandler)
	router.PUT("/diary/:id", handler.UpdateDiaryHandler)
	router.GET("/diary/summary", handler.GetSummaryHandler)

	tests := []struct {
		method string
		path   string
		body   string
		ct     string
		code   int
	}{
		{http.MethodPost, "/diary", `{"name":"x"}`, "application/json", http.StatusOK},
		{http.MethodPost, "/diary/copy", `{"id":1}`, "application/json", http.StatusOK},
		{http.MethodGet, "/diary?page=1&page_size=10", "", "", http.StatusOK},
		{http.MethodPut, "/diary/1", "data=hello", "application/x-www-form-urlencoded", http.StatusOK},
		{http.MethodGet, "/diary/summary", "", "", http.StatusOK},
		{http.MethodPost, "/diary", `{}`, "application/json", http.StatusBadRequest},
		{http.MethodPost, "/diary/copy", `{}`, "application/json", http.StatusBadRequest},
		{http.MethodPut, "/diary/1", "", "", http.StatusBadRequest},
	}

	for _, tc := range tests {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			if tc.ct != "" {
				req.Header.Set("Content-Type", tc.ct)
			}
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			if w.Code != tc.code {
				t.Fatalf("expected %d, got %d, body=%s", tc.code, w.Code, w.Body.String())
			}
		})
	}
}

func TestDiaryHandlerErrorResponses(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := NewHandler(&diaryHandlerErrServiceMock{}, &diaryLoggerMock{})
	router := gin.New()

	router.POST("/diary", handler.CreateDiaryHandler)
	router.POST("/diary/copy", handler.DuplicateDiaryHandler)
	router.GET("/diary", handler.GetDiaryHandler)
	router.PUT("/diary/:id", handler.UpdateDiaryHandler)
	router.GET("/diary/summary", handler.GetSummaryHandler)

	tests := []struct {
		method string
		path   string
		body   string
		ct     string
		code   int
	}{
		{http.MethodPost, "/diary", `{"name":"x"}`, "application/json", http.StatusInternalServerError},
		{http.MethodPost, "/diary/copy", `{"id":1}`, "application/json", http.StatusInternalServerError},
		{http.MethodGet, "/diary?page=1&page_size=10", "", "", http.StatusInternalServerError},
		{http.MethodGet, "/diary/summary", "", "", http.StatusInternalServerError},
		{http.MethodPut, "/diary/1", "data=updated", "application/x-www-form-urlencoded", http.StatusInternalServerError},
		{http.MethodPut, "/diary/1", "data=missing", "application/x-www-form-urlencoded", http.StatusNotFound},
		{http.MethodPost, "/diary", `{`, "application/json", http.StatusBadRequest},
	}

	for _, tc := range tests {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			if tc.ct != "" {
				req.Header.Set("Content-Type", tc.ct)
			}
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			if w.Code != tc.code {
				t.Fatalf("expected %d, got %d, body=%s", tc.code, w.Code, w.Body.String())
			}
		})
	}
}

type diaryDuplicateNotFoundMock struct {
	diaryHandlerServiceMock
}

func (m *diaryDuplicateNotFoundMock) DuplicateDiary(id int) (DiaryDto, error) {
	return DiaryDto{}, fmt.Errorf("duplicate: %w", ErrDiaryNotFound)
}

func TestDuplicateDiaryHandlerMapsMissingDiaryToTranslatedNotFound(t *testing.T) {
	loadDiaryTranslations(t)
	gin.SetMode(gin.TestMode)
	handler := NewHandler(&diaryDuplicateNotFoundMock{}, &diaryLoggerMock{})
	router := gin.New()
	router.POST("/diary/copy", handler.DuplicateDiaryHandler)

	req := httptest.NewRequest(http.MethodPost, "/diary/copy", strings.NewReader(`{"id":99}`))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d: %s", recorder.Code, recorder.Body.String())
	}
	if strings.Contains(recorder.Body.String(), "ERROR_DIARY_NOT_FOUND") {
		t.Fatalf("expected translated message, got %s", recorder.Body.String())
	}
}

func TestDuplicateDiaryHandlerRejectsNonPositiveId(t *testing.T) {
	gin.SetMode(gin.TestMode)
	capturingService := &diaryDuplicateCapturingMock{}
	handler := NewHandler(capturingService, &diaryLoggerMock{})
	router := gin.New()
	router.POST("/diary/copy", handler.DuplicateDiaryHandler)

	for _, body := range []string{`{"id":0}`, `{"id":-3}`} {
		req := httptest.NewRequest(http.MethodPost, "/diary/copy", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, req)
		if recorder.Code != http.StatusBadRequest {
			t.Fatalf("body %s: expected 400, got %d", body, recorder.Code)
		}
	}
	if capturingService.capturedID != 0 {
		t.Fatalf("service must not be called for invalid ids")
	}
}

type diarySummaryCapturingMock struct {
	diaryHandlerServiceMock
	capturedDay time.Time
}

func (m *diarySummaryCapturingMock) GetSummary(day time.Time) (DiarySummary, error) {
	m.capturedDay = day
	return DiarySummary{Date: day, Activities: []ActivityTimeSpent{}}, nil
}

func requestSummary(t *testing.T, service ServiceInterface, path string) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/diary/summary", NewHandler(service, &diaryLoggerMock{}).GetSummaryHandler)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
	return recorder
}

func TestGetSummaryHandlerDefaultsToTodayAtLocalMidnight(t *testing.T) {
	service := &diarySummaryCapturingMock{}
	recorder := requestSummary(t, service, "/diary/summary")

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", recorder.Code, recorder.Body.String())
	}
	now := time.Now()
	expectedDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
	if !service.capturedDay.Equal(expectedDay) {
		t.Fatalf("expected %v, got %v", expectedDay, service.capturedDay)
	}
	if !strings.Contains(recorder.Body.String(), `"activities":[]`) {
		t.Fatalf("expected empty activities array, got %s", recorder.Body.String())
	}
}

func TestGetSummaryHandlerUsesRequestedDate(t *testing.T) {
	service := &diarySummaryCapturingMock{}
	recorder := requestSummary(t, service, "/diary/summary?date=2034-03-05")

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", recorder.Code, recorder.Body.String())
	}
	if !service.capturedDay.Equal(time.Date(2034, 3, 5, 0, 0, 0, 0, time.Local)) {
		t.Fatalf("unexpected day %v", service.capturedDay)
	}
}

func TestGetSummaryHandlerRejectsInvalidDateWithTranslatedMessage(t *testing.T) {
	loadDiaryTranslations(t)
	recorder := requestSummary(t, &diarySummaryCapturingMock{}, "/diary/summary?date=05-03-2034")

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", recorder.Code, recorder.Body.String())
	}
	if strings.Contains(recorder.Body.String(), "ERROR_") {
		t.Fatalf("expected translated message, got %s", recorder.Body.String())
	}
}
