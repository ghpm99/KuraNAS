package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"nas-go/api/internal/config"
)

func TestEmailStatusRouteAnswersWhileTheFeatureIsOff(t *testing.T) {
	previousConfig := config.AppConfig
	t.Cleanup(func() { config.AppConfig = previousConfig })
	config.AppConfig.EmailGoogleClientID = "google-id"
	config.AppConfig.EmailGoogleClientSecret = ""
	config.AppConfig.EmailMSClientID = "microsoft-id"

	router := SetUpRouter()
	RegisterRoutes(router, buildRouteContext())
	request := httptest.NewRequest(http.MethodGet, "/api/v1/email/status", nil)
	request.RemoteAddr = "127.0.0.1:51000"
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200 even without the encryption key, got %d: %s", recorder.Code, recorder.Body.String())
	}
	var featureStatus map[string]bool
	if err := json.Unmarshal(recorder.Body.Bytes(), &featureStatus); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if featureStatus["encryption_key_configured"] || featureStatus["google_configured"] || !featureStatus["microsoft_configured"] {
		t.Fatalf("unexpected status: %v", featureStatus)
	}
}
