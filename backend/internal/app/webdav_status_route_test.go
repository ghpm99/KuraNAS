package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"nas-go/api/internal/config"
)

func fetchWebDAVStatus(t *testing.T, isWebDAVEnabled bool) map[string]any {
	t.Helper()
	previous := config.AppConfig.EnableWebDAV
	t.Cleanup(func() { config.AppConfig.EnableWebDAV = previous })
	config.AppConfig.EnableWebDAV = isWebDAVEnabled

	router := SetUpRouter()
	RegisterRoutes(router, buildRouteContext())
	request := httptest.NewRequest(http.MethodGet, "/api/v1/access-control/webdav", nil)
	request.RemoteAddr = "127.0.0.1:51000"
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Code)
	}
	var body map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	return body
}

func TestWebDAVStatusRouteFollowsTheEnvironmentFlag(t *testing.T) {
	enabledBody := fetchWebDAVStatus(t, true)
	if enabledBody["enabled"] != true || enabledBody["path"] != "/dav/" {
		t.Fatalf("unexpected status with WebDAV enabled: %v", enabledBody)
	}

	disabledBody := fetchWebDAVStatus(t, false)
	if disabledBody["enabled"] != false || disabledBody["path"] != "/dav/" {
		t.Fatalf("unexpected status with WebDAV disabled: %v", disabledBody)
	}
}
