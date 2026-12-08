package jobs

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"

	"nas-go/api/pkg/utils"

	"github.com/gin-gonic/gin"
)

type populatedJobsService struct {
	ServiceInterface
}

func populatedJobDto(id int) JobDto {
	resultTargetType := "screen"
	resultTargetID := "backup"
	startedAt := time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)
	endedAt := time.Date(2026, 12, 3, 10, 5, 0, 0, time.UTC)
	return JobDto{
		ID:              id,
		Type:            "backup_run",
		TypeLabel:       "Backup",
		Priority:        "normal",
		Scope:           JobScopeDto{"path": "/fotos"},
		TargetLabel:     "/fotos",
		Retryable:       true,
		Status:          "failed",
		Progress:        JobProgressDto{TotalSteps: 3, CompletedSteps: 1, RunningSteps: 1, FailedSteps: 1, SkippedSteps: 0, CanceledSteps: 0, Progress: 33},
		CreatedAt:       time.Date(2026, 12, 3, 9, 59, 0, 0, time.UTC),
		StartedAt:       &startedAt,
		EndedAt:         &endedAt,
		CancelRequested: false,
		LastError:       "falha",

		ResultTargetType: &resultTargetType,
		ResultTargetID:   &resultTargetID,
	}
}

func (populatedJobsService) GetJobByID(id int) (JobDto, error) { return populatedJobDto(id), nil }

func (populatedJobsService) ListJobs(JobFilter, int, int) (utils.PaginationResponse[JobDto], error) {
	return utils.PaginationResponse[JobDto]{
		Items:      []JobDto{populatedJobDto(1)},
		Pagination: utils.Pagination{Page: 1, PageSize: 20},
	}, nil
}

func (populatedJobsService) GetStepsByJobID(jobID int) ([]StepDto, error) {
	startedAt := time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)
	endedAt := time.Date(2026, 12, 3, 10, 1, 0, 0, time.UTC)
	return []StepDto{{
		ID:          9,
		JobID:       jobID,
		Type:        "scan",
		Status:      "failed",
		DependsOn:   []int{8},
		Attempts:    1,
		MaxAttempts: 3,
		LastError:   "falha",
		Progress:    50,
		Payload:     map[string]any{},
		CreatedAt:   time.Date(2026, 12, 3, 9, 59, 0, 0, time.UTC),
		StartedAt:   &startedAt,
		EndedAt:     &endedAt,
	}}, nil
}

func (populatedJobsService) CancelJob(int) error { return nil }

func (populatedJobsService) RetryJob(jobID int) (JobDto, error) {
	return populatedJobDto(jobID + 1), nil
}

var jobItemShape = map[string]string{
	"id":               "number",
	"type":             "string",
	"type_label":       "string",
	"priority":         "string",
	"scope":            "object",
	"target_label":     "string",
	"retryable":        "boolean",
	"status":           "string",
	"progress":         "object",
	"created_at":       "string",
	"started_at":       "string",
	"ended_at":         "string",
	"cancel_requested": "boolean",
	"last_error":       "string",

	"result_target_type": "string",
	"result_target_id":   "string",
}

var jobProgressShape = map[string]string{
	"total_steps":     "number",
	"completed_steps": "number",
	"running_steps":   "number",
	"failed_steps":    "number",
	"skipped_steps":   "number",
	"canceled_steps":  "number",
	"progress":        "number",
}

var stepItemShape = map[string]string{
	"id":           "number",
	"job_id":       "number",
	"type":         "string",
	"type_label":   "string",
	"status":       "string",
	"depends_on":   "array",
	"attempts":     "number",
	"max_attempts": "number",
	"last_error":   "string",
	"progress":     "number",
	"payload":      "object",
	"created_at":   "string",
	"started_at":   "string",
	"ended_at":     "string",
}

var paginationShape = map[string]string{
	"page":      "number",
	"page_size": "number",
	"has_next":  "boolean",
	"has_prev":  "boolean",
}

func jsonTypeName(value any) string {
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

func decodeJSONObject(t *testing.T, body []byte) map[string]any {
	t.Helper()
	var object map[string]any
	if err := json.Unmarshal(body, &object); err != nil {
		t.Fatalf("body is not a JSON object: %s (err %v)", body, err)
	}
	return object
}

func assertObjectShape(t *testing.T, label string, object map[string]any, expectedShape map[string]string) {
	t.Helper()
	actualShape := map[string]string{}
	for key, value := range object {
		actualShape[key] = jsonTypeName(value)
	}
	if !reflect.DeepEqual(actualShape, expectedShape) {
		t.Fatalf("%s shape mismatch:\n got  %v\n want %v", label, actualShape, expectedShape)
	}
}

func assertJobShape(t *testing.T, label string, job map[string]any) {
	t.Helper()
	assertObjectShape(t, label, job, jobItemShape)
	assertObjectShape(t, label+" progress", job["progress"].(map[string]any), jobProgressShape)
}

func newJobsContractRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	handler := NewHandler(populatedJobsService{})
	router := gin.New()
	router.GET("/jobs", handler.ListJobsHandler)
	router.GET("/jobs/:id", handler.GetJobByIDHandler)
	router.GET("/jobs/:id/steps", handler.GetStepsByJobIDHandler)
	router.POST("/jobs/:id/cancel", handler.CancelJobHandler)
	router.POST("/jobs/:id/retry", handler.RetryJobHandler)
	return router
}

func requestJobsContract(method string, path string) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	newJobsContractRouter().ServeHTTP(recorder, httptest.NewRequest(method, path, nil))
	return recorder
}

func TestJobsContractListEnvelopeAndItemKeys(t *testing.T) {
	recorder := requestJobsContract(http.MethodGet, "/jobs")

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Code)
	}
	envelope := decodeJSONObject(t, recorder.Body.Bytes())
	assertObjectShape(t, "list envelope", envelope, map[string]string{"items": "array", "pagination": "object"})
	assertObjectShape(t, "pagination", envelope["pagination"].(map[string]any), paginationShape)
	items := envelope["items"].([]any)
	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
	assertJobShape(t, "list item", items[0].(map[string]any))
}

func TestJobsContractDetailMatchesListItemKeys(t *testing.T) {
	recorder := requestJobsContract(http.MethodGet, "/jobs/1")

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Code)
	}
	assertJobShape(t, "detail", decodeJSONObject(t, recorder.Body.Bytes()))
}

func TestJobsContractStepsReturnArrayOfStepKeys(t *testing.T) {
	recorder := requestJobsContract(http.MethodGet, "/jobs/1/steps")

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Code)
	}
	var steps []map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &steps); err != nil {
		t.Fatalf("body is not a JSON array: %s (err %v)", recorder.Body.String(), err)
	}
	if len(steps) != 1 {
		t.Fatalf("expected 1 step, got %d", len(steps))
	}
	assertObjectShape(t, "step", steps[0], stepItemShape)
	if payload := steps[0]["payload"].(map[string]any); len(payload) != 0 {
		t.Fatalf("expected empty payload object, got %v", payload)
	}
}

func TestJobsContractCancelReturnsMessageOnly(t *testing.T) {
	recorder := requestJobsContract(http.MethodPost, "/jobs/1/cancel")

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Code)
	}
	assertObjectShape(t, "cancel", decodeJSONObject(t, recorder.Body.Bytes()), map[string]string{"message": "string"})
}

func TestJobsContractRetryReturnsCreatedJobKeys(t *testing.T) {
	recorder := requestJobsContract(http.MethodPost, "/jobs/1/retry")

	if recorder.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", recorder.Code)
	}
	body := decodeJSONObject(t, recorder.Body.Bytes())
	assertJobShape(t, "retry", body)
	if body["id"] != float64(2) {
		t.Fatalf("expected new job id 2, got %v", body["id"])
	}
}

func TestJobDtoSerializesAbsentResultTargetAsNull(t *testing.T) {
	encoded, err := json.Marshal(JobDto{ID: 1})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	job := decodeJSONObject(t, encoded)
	for _, key := range []string{"result_target_type", "result_target_id"} {
		value, isPresent := job[key]
		if !isPresent || value != nil {
			t.Fatalf("expected %s present and null, got %v (present=%v)", key, value, isPresent)
		}
	}
}

func (populatedJobsService) CountActiveJobs() (ActiveJobsCountDto, error) {
	return ActiveJobsCountDto{}, nil
}
