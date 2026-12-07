package accesscontrol

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func getWebDAVStatus(t *testing.T, handler *WebDAVStatusHandler) (int, map[string]any) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/access-control/webdav", handler.GetWebDAVStatusHandler)

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/access-control/webdav", nil))

	var body map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	return recorder.Code, body
}

func TestGetWebDAVStatusHandlerReportsEnabledWithMountPath(t *testing.T) {
	status, body := getWebDAVStatus(t, NewWebDAVStatusHandler(true, "/dav/"))

	if status != http.StatusOK {
		t.Fatalf("expected 200, got %d", status)
	}
	if body["enabled"] != true || body["path"] != "/dav/" {
		t.Fatalf("unexpected body %v", body)
	}
}

func TestGetWebDAVStatusHandlerReportsDisabledStillWithPath(t *testing.T) {
	status, body := getWebDAVStatus(t, NewWebDAVStatusHandler(false, "/dav/"))

	if status != http.StatusOK {
		t.Fatalf("expected 200, got %d", status)
	}
	if body["enabled"] != false || body["path"] != "/dav/" {
		t.Fatalf("unexpected body %v", body)
	}
}
