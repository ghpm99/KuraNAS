package storagepaths

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"nas-go/api/internal/storagepath"

	"github.com/gin-gonic/gin"
)

type checkPathServiceMock struct {
	receivedPath string
	receivedKind string
	checkErr     error
}

func (mock *checkPathServiceMock) CheckPath(candidatePath string, kind string) error {
	mock.receivedPath = candidatePath
	mock.receivedKind = kind
	return mock.checkErr
}

func performCheck(t *testing.T, service ServiceInterface, body string) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/storage-paths/check", NewHandler(service).CheckPathHandler)
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/storage-paths/check", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(recorder, request)
	return recorder
}

func decodeVerdict(t *testing.T, recorder *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	verdict := map[string]any{}
	if err := json.Unmarshal(recorder.Body.Bytes(), &verdict); err != nil {
		t.Fatalf("decode body %q: %v", recorder.Body.String(), err)
	}
	return verdict
}

func TestCheckPathHandlerDecodesPathAndKindAndAnswersUsable(t *testing.T) {
	service := &checkPathServiceMock{}

	recorder := performCheck(t, service, `{"path":"/mnt/cold","kind":"cold_tier"}`)

	if recorder.Code != http.StatusOK || service.receivedPath != "/mnt/cold" || service.receivedKind != "cold_tier" {
		t.Fatalf("status=%d path=%q kind=%q", recorder.Code, service.receivedPath, service.receivedKind)
	}
	if verdict := decodeVerdict(t, recorder); verdict["ok"] != true {
		t.Fatalf("expected ok=true, got %v", verdict)
	}
}

func TestCheckPathHandlerAnswersReasonWith200WhenUnusable(t *testing.T) {
	service := &checkPathServiceMock{checkErr: storagepath.ErrPathNotWritable}

	recorder := performCheck(t, service, `{"path":"/mnt/cold","kind":"cold_tier"}`)

	verdict := decodeVerdict(t, recorder)
	if recorder.Code != http.StatusOK || verdict["ok"] != false || verdict["message"] == "" {
		t.Fatalf("status=%d verdict=%v", recorder.Code, verdict)
	}
}

func TestCheckPathHandlerRejectsMalformedBodyAndUnknownKind(t *testing.T) {
	if recorder := performCheck(t, &checkPathServiceMock{}, `{`); recorder.Code != http.StatusBadRequest {
		t.Fatalf("malformed body status=%d", recorder.Code)
	}
	if recorder := performCheck(t, &checkPathServiceMock{checkErr: ErrUnknownAreaKind}, `{"path":"/x","kind":"music"}`); recorder.Code != http.StatusBadRequest {
		t.Fatalf("unknown kind status=%d", recorder.Code)
	}
}

func TestCheckPathHandlerAnswers500WhenAreasCannotBeRead(t *testing.T) {
	recorder := performCheck(t, &checkPathServiceMock{checkErr: errors.New("db down")}, `{"path":"/x","kind":"cold_tier"}`)
	if recorder.Code != http.StatusInternalServerError || strings.Contains(recorder.Body.String(), "db down") {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
}
