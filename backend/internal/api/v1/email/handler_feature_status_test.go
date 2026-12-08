package email

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestResolveFeatureStatus(t *testing.T) {
	cases := []struct {
		name           string
		statusConfig   FeatureStatusConfig
		expectedStatus FeatureStatusDto
	}{
		{"nothing configured", FeatureStatusConfig{}, FeatureStatusDto{}},
		{"google without secret", FeatureStatusConfig{IsEncryptionKeyUsable: true, GoogleClientID: "id"}, FeatureStatusDto{EncryptionKeyConfigured: true}},
		{"everything configured", FeatureStatusConfig{IsEncryptionKeyUsable: true, GoogleClientID: "id", GoogleClientSecret: "secret", MicrosoftClientID: "ms"}, FeatureStatusDto{EncryptionKeyConfigured: true, GoogleConfigured: true, MicrosoftConfigured: true}},
	}
	for _, testCase := range cases {
		if resolved := ResolveFeatureStatus(testCase.statusConfig); resolved != testCase.expectedStatus {
			t.Fatalf("%s: expected %+v, got %+v", testCase.name, testCase.expectedStatus, resolved)
		}
	}
}

func TestFeatureStatusHandlerAnswersTheFixedStatus(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/email/status", FeatureStatusHandler(FeatureStatusDto{MicrosoftConfigured: true}))

	response := performRequest(router, http.MethodGet, "/email/status", "")
	if response.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", response.Code)
	}
	var decodedStatus map[string]bool
	if err := json.Unmarshal(response.Body.Bytes(), &decodedStatus); err != nil {
		t.Fatalf("decode: %v", err)
	}
	expectedFields := map[string]bool{"encryption_key_configured": false, "google_configured": false, "microsoft_configured": true}
	for fieldName, expectedValue := range expectedFields {
		actualValue, isPresent := decodedStatus[fieldName]
		if !isPresent || actualValue != expectedValue {
			t.Fatalf("field %s: expected %v, got %v (present=%v)", fieldName, expectedValue, actualValue, isPresent)
		}
	}
}
