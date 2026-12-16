package vault

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestSetupEndpointContract(t *testing.T) {
	fixture := newVaultFixture(t)

	recorder := fixture.do(http.MethodPost, "/setup", "", "")

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", recorder.Code, recorder.Body.String())
	}
	body := decodeBody(t, recorder)
	for _, field := range []string{"secret", "otpauth_url", "qr_png_base64"} {
		if text, _ := body[field].(string); text == "" {
			t.Fatalf("field %s missing in %v", field, body)
		}
	}
}

func TestConfirmSetupEndpointContract(t *testing.T) {
	fixture := newVaultFixture(t)

	_, confirmation := fixture.configure(t)

	recoveryCodes, _ := confirmation["recovery_codes"].([]any)
	if len(recoveryCodes) != 10 {
		t.Fatalf("expected 10 recovery codes, got %v", confirmation["recovery_codes"])
	}
	for _, field := range []string{"session_token", "session_expires_at"} {
		if text, _ := confirmation[field].(string); text == "" {
			t.Fatalf("field %s missing", field)
		}
	}
}

func TestConfirmSetupEndpointRejectsInvalidCodeAndBadBody(t *testing.T) {
	fixture := newVaultFixture(t)
	fixture.do(http.MethodPost, "/setup", "", "")

	wrongCode := fixture.do(http.MethodPost, "/setup/confirm", `{"code":"000000"}`, "")
	badBody := fixture.do(http.MethodPost, "/setup/confirm", `not json`, "")

	if wrongCode.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for a wrong code, got %d", wrongCode.Code)
	}
	if badBody.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for a malformed body, got %d", badBody.Code)
	}
}

func TestSetupEndpointAnswers409WhenConfiguredAndAllowsReconfigurationWithSession(t *testing.T) {
	fixture := newVaultFixture(t)
	_, confirmation := fixture.configure(t)

	withoutSession := fixture.do(http.MethodPost, "/setup", "", "")
	withSession := fixture.do(http.MethodPost, "/setup", "", confirmation["session_token"].(string))

	if withoutSession.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d", withoutSession.Code)
	}
	if withSession.Code != http.StatusOK {
		t.Fatalf("expected 200 with an open session, got %d", withSession.Code)
	}
}

func TestSetupConfirmWithoutPendingSetupAnswers409(t *testing.T) {
	fixture := newVaultFixture(t)
	body, _ := json.Marshal(map[string]string{"code": "123456"})

	recorder := fixture.do(http.MethodPost, "/setup/confirm", string(body), "")

	if recorder.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d", recorder.Code)
	}
}
