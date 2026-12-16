package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"nas-go/api/pkg/i18n"
)

func performLocalRequest(t *testing.T, method string, path string) *httptest.ResponseRecorder {
	t.Helper()
	router := SetUpRouter()
	RegisterRoutes(router, buildRouteContext())
	request := httptest.NewRequest(method, path, nil)
	request.RemoteAddr = "127.0.0.1:51000"
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	return recorder
}

func TestVaultRoutesAnswer503WithTranslatedErrorWhenKeyIsMissing(t *testing.T) {
	routes := []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/v1/vault/status"},
		{http.MethodPost, "/api/v1/vault/setup"},
		{http.MethodPost, "/api/v1/vault/unlock"},
		{http.MethodGet, "/api/v1/vault/items"},
		{http.MethodDelete, "/api/v1/vault/items/3"},
	}

	for _, route := range routes {
		t.Run(route.method+" "+route.path, func(t *testing.T) {
			recorder := performLocalRequest(t, route.method, route.path)

			if recorder.Code != http.StatusServiceUnavailable {
				t.Fatalf("expected 503, got %d: %s", recorder.Code, recorder.Body.String())
			}
			var body map[string]string
			if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
				t.Fatalf("decode body: %v", err)
			}
			if body["error"] != i18n.GetMessage("VAULT_FEATURE_DISABLED_NO_KEY") {
				t.Fatalf("unexpected error message %q", body["error"])
			}
		})
	}
}

func TestRestOfTheAPIKeepsAnsweringWhenVaultIsOff(t *testing.T) {
	recorder := performLocalRequest(t, http.MethodGet, "/api/v1/email/status")

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", recorder.Code, recorder.Body.String())
	}
}
