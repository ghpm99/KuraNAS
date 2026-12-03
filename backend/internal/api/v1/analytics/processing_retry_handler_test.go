package analytics

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func (s *serviceStub) RetryFailedProcessing(stage ProcessingStage) (ProcessingRetryDto, error) {
	s.retryCalls = append(s.retryCalls, stage)
	return s.retryToReturn, s.err
}

func postRetryFailed(t *testing.T, stub *serviceStub, body string) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/analytics/processing/retry-failed", NewHandler(stub).RetryFailedProcessingHandler)
	request := httptest.NewRequest(http.MethodPost, "/analytics/processing/retry-failed", strings.NewReader(body))
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	return recorder
}

func decodeBody(t *testing.T, recorder *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid json %q: %v", recorder.Body.String(), err)
	}
	return body
}

func TestHandlerRetryFailedAcceptedWithStage(t *testing.T) {
	jobID := 6291
	stub := &serviceStub{retryToReturn: ProcessingRetryDto{JobID: &jobID}}
	recorder := postRetryFailed(t, stub, `{"stage": "thumbnail"}`)

	if recorder.Code != http.StatusAccepted {
		t.Fatalf("expected 202, got %d", recorder.Code)
	}
	body := decodeBody(t, recorder)
	assertKeys(t, "body", []string{"job_id"}, body)
	if body["job_id"] != float64(6291) {
		t.Fatalf("unexpected job_id: %v", body["job_id"])
	}
	if len(stub.retryCalls) != 1 || stub.retryCalls[0] != ProcessingStageThumbnail {
		t.Fatalf("unexpected stage: %v", stub.retryCalls)
	}
}

func TestHandlerRetryFailedWithoutFailuresReturnsNullJobID(t *testing.T) {
	for name, body := range map[string]string{"no body": "", "empty object": `{}`} {
		stub := &serviceStub{}
		recorder := postRetryFailed(t, stub, body)

		if recorder.Code != http.StatusOK {
			t.Fatalf("%s: expected 200, got %d", name, recorder.Code)
		}
		decoded := decodeBody(t, recorder)
		jobID, hasJobID := decoded["job_id"]
		if !hasJobID || jobID != nil {
			t.Fatalf("%s: expected job_id null, got %v", name, decoded)
		}
		if len(stub.retryCalls) != 1 || stub.retryCalls[0] != "" {
			t.Fatalf("%s: expected all stages, got %v", name, stub.retryCalls)
		}
	}
}

func TestHandlerRetryFailedRejectsInvalidInput(t *testing.T) {
	for _, body := range []string{`{"stage": "bogus"}`, `{not json`} {
		stub := &serviceStub{}
		recorder := postRetryFailed(t, stub, body)

		if recorder.Code != http.StatusBadRequest {
			t.Fatalf("%s: expected 400, got %d", body, recorder.Code)
		}
		assertKeys(t, "error body", []string{"error"}, decodeBody(t, recorder))
		if len(stub.retryCalls) != 0 {
			t.Fatalf("%s: service must not be called", body)
		}
	}
}

func TestHandlerRetryFailedInternalErrorHidesRawError(t *testing.T) {
	stub := &serviceStub{err: ErrProcessingRetryUnavailable}
	recorder := postRetryFailed(t, stub, "")

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", recorder.Code)
	}
	if strings.Contains(recorder.Body.String(), ErrProcessingRetryUnavailable.Error()) {
		t.Fatalf("raw error leaked: %s", recorder.Body.String())
	}
}
