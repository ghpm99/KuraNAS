package files

import (
	"bytes"
	"database/sql"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"nas-go/api/pkg/applog"
	"nas-go/api/pkg/logger"

	"github.com/gin-gonic/gin"
)

const transferRawFailure = "boom-secret-internal-detail"

type transferFailingService struct {
	ServiceInterface
	failure error
}

func (service *transferFailingService) UploadFilesWithOptions(int, []*multipart.FileHeader, UploadOptions) (UploadFilesResult, error) {
	return UploadFilesResult{}, service.failure
}
func (service *transferFailingService) InitUpload(UploadInitRequest) (UploadInitResult, error) {
	return UploadInitResult{}, service.failure
}
func (service *transferFailingService) UploadChunk(string, int64, *multipart.FileHeader) (int64, error) {
	return 0, service.failure
}
func (service *transferFailingService) GetUploadSessionStatus(string) (UploadSessionStatus, error) {
	return UploadSessionStatus{}, service.failure
}
func (service *transferFailingService) CompleteUpload(string) (UploadCompleteResult, error) {
	return UploadCompleteResult{}, service.failure
}
func (service *transferFailingService) CancelUpload(string) error { return service.failure }
func (service *transferFailingService) GetFileById(int) (FileDto, error) {
	return FileDto{}, service.failure
}

type transferRecordingLogger struct {
	filesLoggerMock
	calls []string
}

func (recorder *transferRecordingLogger) CreateLog(log logger.LoggerModel, object interface{}) (logger.LoggerModel, error) {
	recorder.calls = append(recorder.calls, "CreateLog")
	return log, nil
}
func (recorder *transferRecordingLogger) UpdateLog(log logger.LoggerModel) error {
	recorder.calls = append(recorder.calls, "UpdateLog")
	return nil
}
func (recorder *transferRecordingLogger) CompleteWithSuccessLog(log logger.LoggerModel) error {
	recorder.calls = append(recorder.calls, "CompleteWithSuccessLog")
	return nil
}
func (recorder *transferRecordingLogger) CompleteWithErrorLog(log logger.LoggerModel, err error) error {
	recorder.calls = append(recorder.calls, "CompleteWithErrorLog")
	return nil
}

func captureTransferForensicLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	forensicLog := &bytes.Buffer{}
	applog.Setup(applog.Options{Writer: forensicLog})
	t.Cleanup(func() { applog.Setup(applog.Options{}) })
	return forensicLog
}

func newTransferErrorRouter(service ServiceInterface, loggerService logger.LoggerServiceInterface) *gin.Engine {
	gin.SetMode(gin.TestMode)
	handler := NewHandler(service, &filesRecentServiceMock{}, loggerService)
	router := gin.New()
	router.POST("/files/upload", handler.UploadFilesHandler)
	router.POST("/files/upload/init", handler.InitUploadHandler)
	router.POST("/files/upload/chunk", handler.UploadChunkHandler)
	router.GET("/files/upload/:upload_id", handler.GetUploadStatusHandler)
	router.POST("/files/upload/complete", handler.CompleteUploadHandler)
	router.DELETE("/files/upload/:upload_id", handler.CancelUploadHandler)
	router.GET("/files/blob/:id", handler.GetBlobFileHandler)
	router.GET("/files/download/:id", handler.DownloadFileHandler)
	return router
}

func buildMultipartRequest(t *testing.T, target string, fields map[string]string, withChunk bool) *http.Request {
	t.Helper()
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	for name, value := range fields {
		if err := writer.WriteField(name, value); err != nil {
			t.Fatal(err)
		}
	}
	if withChunk {
		part, err := writer.CreateFormFile("chunk", "part.bin")
		if err != nil {
			t.Fatal(err)
		}
		part.Write([]byte("abc"))
	}
	writer.Close()
	request := httptest.NewRequest(http.MethodPost, target, body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	return request
}

func transferRequests(t *testing.T) []struct {
	name      string
	request   *http.Request
	routePath string
} {
	return []struct {
		name      string
		request   *http.Request
		routePath string
	}{
		{"upload files", buildMultipartRequest(t, "/files/upload", map[string]string{}, false), "/files/upload"},
		{"init", httptest.NewRequest(http.MethodPost, "/files/upload/init", strings.NewReader(`{"file_name":"a.txt","size":3}`)), "/files/upload/init"},
		{"chunk", buildMultipartRequest(t, "/files/upload/chunk", map[string]string{"offset": "0", "upload_id": "x"}, true), "/files/upload/chunk"},
		{"status", httptest.NewRequest(http.MethodGet, "/files/upload/abc", nil), "/files/upload/:upload_id"},
		{"complete", httptest.NewRequest(http.MethodPost, "/files/upload/complete", strings.NewReader(`{"upload_id":"abc"}`)), "/files/upload/complete"},
		{"cancel", httptest.NewRequest(http.MethodDelete, "/files/upload/abc", nil), "/files/upload/:upload_id"},
	}
}

func TestTransferServerErrorsReachForensicLogWithRequestContext(t *testing.T) {
	forensicLog := captureTransferForensicLog(t)
	router := newTransferErrorRouter(&transferFailingService{failure: errors.New(transferRawFailure)}, &filesLoggerMock{})

	for _, scenario := range transferRequests(t) {
		forensicLog.Reset()
		scenario.request.Header.Set("Content-Type", firstNonEmpty(scenario.request.Header.Get("Content-Type"), "application/json"))
		recorder := httptest.NewRecorder()

		router.ServeHTTP(recorder, scenario.request)

		if recorder.Code != http.StatusInternalServerError {
			t.Fatalf("%s: expected 500, got %d: %s", scenario.name, recorder.Code, recorder.Body.String())
		}
		if strings.Contains(recorder.Body.String(), transferRawFailure) {
			t.Fatalf("%s: response leaks raw error: %s", scenario.name, recorder.Body.String())
		}
		logged := forensicLog.String()
		for _, expected := range []string{"method=" + scenario.request.Method, "path=" + scenario.routePath, "status=500", "ip=", transferRawFailure, "stack="} {
			if !strings.Contains(logged, expected) {
				t.Fatalf("%s: log missing %q:\n%s", scenario.name, expected, logged)
			}
		}
	}
}

func firstNonEmpty(first string, fallback string) string {
	if first != "" {
		return first
	}
	return fallback
}

func TestTransferExpectedRefusalsAreLoggedWithoutStack(t *testing.T) {
	scenarios := []struct {
		name         string
		failure      error
		request      *http.Request
		routePath    string
		expectedCode int
	}{
		{"status unknown session", newFileOperationError(http.StatusNotFound, "ERROR_UPLOAD_NOT_FOUND", nil), httptest.NewRequest(http.MethodGet, "/files/upload/abc", nil), "/files/upload/:upload_id", http.StatusNotFound},
		{"complete unknown session", newFileOperationError(http.StatusNotFound, "ERROR_UPLOAD_NOT_FOUND", nil), httptest.NewRequest(http.MethodPost, "/files/upload/complete", strings.NewReader(`{"upload_id":"abc"}`)), "/files/upload/complete", http.StatusNotFound},
		{"upload name conflict", newFileOperationError(http.StatusConflict, "ERROR_FILE_ALREADY_EXISTS", nil), buildMultipartRequest(t, "/files/upload", map[string]string{}, false), "/files/upload", http.StatusConflict},
		{"chunk offset mismatch", &UploadOffsetMismatchError{ReceivedSize: 7}, buildMultipartRequest(t, "/files/upload/chunk", map[string]string{"offset": "0", "upload_id": "x"}, true), "/files/upload/chunk", http.StatusConflict},
		{"chunk missing part", nil, buildMultipartRequest(t, "/files/upload/chunk", map[string]string{"offset": "0"}, false), "/files/upload/chunk", http.StatusBadRequest},
		{"chunk invalid offset", nil, buildMultipartRequest(t, "/files/upload/chunk", map[string]string{"offset": "-1"}, true), "/files/upload/chunk", http.StatusBadRequest},
	}

	for _, scenario := range scenarios {
		forensicLog := captureTransferForensicLog(t)
		router := newTransferErrorRouter(&transferFailingService{failure: scenario.failure}, &filesLoggerMock{})
		if scenario.request.Header.Get("Content-Type") == "" {
			scenario.request.Header.Set("Content-Type", "application/json")
		}
		recorder := httptest.NewRecorder()

		router.ServeHTTP(recorder, scenario.request)

		if recorder.Code != scenario.expectedCode {
			t.Fatalf("%s: expected %d, got %d: %s", scenario.name, scenario.expectedCode, recorder.Code, recorder.Body.String())
		}
		logged := forensicLog.String()
		for _, expected := range []string{"method=" + scenario.request.Method, "path=" + scenario.routePath, "status=" + strconv.Itoa(scenario.expectedCode)} {
			if !strings.Contains(logged, expected) {
				t.Fatalf("%s: log missing %q:\n%s", scenario.name, expected, logged)
			}
		}
		if strings.Contains(logged, "stack=") {
			t.Fatalf("%s: refusal must not log a stack:\n%s", scenario.name, logged)
		}
	}
}

func TestUploadChunkOffsetMismatchKeepsResponseBody(t *testing.T) {
	router := newTransferErrorRouter(&transferFailingService{failure: &UploadOffsetMismatchError{ReceivedSize: 7}}, &filesLoggerMock{})
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, buildMultipartRequest(t, "/files/upload/chunk", map[string]string{"offset": "0", "upload_id": "x"}, true))

	if recorder.Code != http.StatusConflict || !strings.Contains(recorder.Body.String(), `"received_size":7`) {
		t.Fatalf("unexpected response %d: %s", recorder.Code, recorder.Body.String())
	}
}

func TestUploadChunkNeverWritesToDatabaseLog(t *testing.T) {
	recorder := &transferRecordingLogger{}
	router := newTransferErrorRouter(&transferFailingService{}, recorder)
	for _, failure := range []error{nil, &UploadOffsetMismatchError{ReceivedSize: 1}, errors.New(transferRawFailure)} {
		router = newTransferErrorRouter(&transferFailingService{failure: failure}, recorder)
		router.ServeHTTP(httptest.NewRecorder(), buildMultipartRequest(t, "/files/upload/chunk", map[string]string{"offset": "0", "upload_id": "x"}, true))
	}
	router.ServeHTTP(httptest.NewRecorder(), buildMultipartRequest(t, "/files/upload/chunk", map[string]string{"offset": "0"}, false))

	if len(recorder.calls) != 0 {
		t.Fatalf("chunk must not touch the logger, got %v", recorder.calls)
	}
}

func TestTransferOperationErrorFinalizesDatabaseLogOnceWithoutDuplicatingFileLog(t *testing.T) {
	recorder := &transferRecordingLogger{}
	router := newTransferErrorRouter(&transferFailingService{failure: errors.New(transferRawFailure)}, recorder)

	router.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodDelete, "/files/upload/abc", nil))

	expectedCalls := []string{"CreateLog", "UpdateLog"}
	if strings.Join(recorder.calls, ",") != strings.Join(expectedCalls, ",") {
		t.Fatalf("expected %v, got %v", expectedCalls, recorder.calls)
	}
}

func TestContentLookupAndOpenErrorsReachForensicLogWithRequestContext(t *testing.T) {
	forensicLog := captureTransferForensicLog(t)
	router := newTransferErrorRouter(&transferFailingService{failure: errors.New(transferRawFailure)}, &filesLoggerMock{})

	for _, target := range []string{"/files/blob/1", "/files/download/1"} {
		forensicLog.Reset()
		recorder := httptest.NewRecorder()

		router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, target, nil))

		if recorder.Code != http.StatusInternalServerError {
			t.Fatalf("%s: expected 500, got %d", target, recorder.Code)
		}
		logged := forensicLog.String()
		routePath := strings.TrimSuffix(target, "1") + ":id"
		for _, expected := range []string{"method=GET", "path=" + routePath, "status=500", "ip=", "stack="} {
			if !strings.Contains(logged, expected) {
				t.Fatalf("%s: log missing %q:\n%s", target, expected, logged)
			}
		}
	}
}

func TestContentLookupNotFoundIsNotLogged(t *testing.T) {
	forensicLog := captureTransferForensicLog(t)
	router := newTransferErrorRouter(&transferFailingService{failure: sql.ErrNoRows}, &filesLoggerMock{})
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/files/blob/1", nil))

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", recorder.Code)
	}
	if forensicLog.Len() != 0 {
		t.Fatalf("404 must not be logged: %s", forensicLog.String())
	}
}

func TestContentOpenErrorReachesForensicLogWithRequestContext(t *testing.T) {
	forensicLog := captureTransferForensicLog(t)
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/files/blob/:id", func(c *gin.Context) {
		respondContentOpenError(c, errors.New(transferRawFailure))
	})
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/files/blob/1", nil))

	logged := forensicLog.String()
	for _, expected := range []string{"method=GET", "path=/files/blob/:id", "status=500", "ip=", "stack="} {
		if !strings.Contains(logged, expected) {
			t.Fatalf("log missing %q:\n%s", expected, logged)
		}
	}
}
