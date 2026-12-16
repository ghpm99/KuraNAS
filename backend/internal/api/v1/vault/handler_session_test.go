package vault

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"
)

func unlockBody(t *testing.T, fixture *vaultFixture, secret string) string {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"code": authenticatorCode(t, secret, fixture.clock.Now())})
	return string(body)
}

func openSession(t *testing.T, fixture *vaultFixture, secret string) string {
	t.Helper()
	fixture.clock.Advance(time.Minute)
	recorder := fixture.do(http.MethodPost, "/unlock", unlockBody(t, fixture, secret), "")
	if recorder.Code != http.StatusOK {
		t.Fatalf("unlock failed: %d %s", recorder.Code, recorder.Body.String())
	}
	return decodeBody(t, recorder)["session_token"].(string)
}

func TestUnlockEndpointContract(t *testing.T) {
	fixture := newVaultFixture(t)
	secret, _ := fixture.configure(t)
	fixture.clock.Advance(time.Minute)

	recorder := fixture.do(http.MethodPost, "/unlock", unlockBody(t, fixture, secret), "")

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", recorder.Code, recorder.Body.String())
	}
	body := decodeBody(t, recorder)
	if body["session_token"] == "" || body["session_expires_at"] == "" {
		t.Fatalf("incomplete session: %v", body)
	}
}

func TestUnlockEndpointInvalidCodeAnswers401WithRemainingAttempts(t *testing.T) {
	fixture := newVaultFixture(t)
	fixture.configure(t)

	recorder := fixture.do(http.MethodPost, "/unlock", `{"code":"000000"}`, "")

	body := decodeBody(t, recorder)
	if recorder.Code != http.StatusUnauthorized || body["remaining_attempts"] != float64(4) || body["error"] == "" {
		t.Fatalf("unexpected response %d %v", recorder.Code, body)
	}
}

func TestUnlockEndpointAnswers429WithLockedUntilAfterFiveFailures(t *testing.T) {
	fixture := newVaultFixture(t)
	fixture.configure(t)
	var recorder = fixture.do(http.MethodPost, "/unlock", `{"code":"000000"}`, "")
	for attempt := 1; attempt < 5; attempt++ {
		recorder = fixture.do(http.MethodPost, "/unlock", `{"code":"000000"}`, "")
	}

	body := decodeBody(t, recorder)
	lockedUntil, _ := time.Parse(time.RFC3339Nano, body["locked_until"].(string))
	if recorder.Code != http.StatusTooManyRequests || !lockedUntil.Equal(fixture.clock.Now().Add(5*time.Minute)) {
		t.Fatalf("unexpected response %d %v", recorder.Code, body)
	}
}

func TestUnlockEndpointRejectsMalformedAndAmbiguousBodies(t *testing.T) {
	fixture := newVaultFixture(t)
	fixture.configure(t)

	for _, body := range []string{`nope`, `{}`, `{"code":"123456","recovery_code":"aaaa-bbbb"}`} {
		if recorder := fixture.do(http.MethodPost, "/unlock", body, ""); recorder.Code != http.StatusBadRequest {
			t.Fatalf("body %q: expected 400, got %d", body, recorder.Code)
		}
	}
}

func TestUnlockEndpointBeforeSetupAnswers409(t *testing.T) {
	fixture := newVaultFixture(t)

	if recorder := fixture.do(http.MethodPost, "/unlock", `{"code":"123456"}`, ""); recorder.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d", recorder.Code)
	}
}

func TestProtectedRoutesAnswer401LockedWithoutAValidSession(t *testing.T) {
	fixture := newVaultFixture(t)
	fixture.configure(t)

	for _, route := range []struct{ method, path string }{
		{http.MethodPost, "/lock"},
		{http.MethodPost, "/recovery-codes"},
	} {
		for _, token := range []string{"", "forged-token"} {
			recorder := fixture.do(route.method, route.path, "", token)
			body := decodeBody(t, recorder)
			if recorder.Code != http.StatusUnauthorized || body["reason"] != "locked" || body["error"] == "" {
				t.Fatalf("%s %s with %q: unexpected %d %v", route.method, route.path, token, recorder.Code, body)
			}
		}
	}
}

func TestValidRequestRenewsTheSessionAndReturnsTheNewDeadline(t *testing.T) {
	fixture := newVaultFixture(t)
	secret, _ := fixture.configure(t)
	token := openSession(t, fixture, secret)
	fixture.clock.Advance(4 * time.Minute)

	recorder := fixture.do(http.MethodPost, "/recovery-codes", "", token)

	expiresAt, err := time.Parse(time.RFC3339, recorder.Header().Get(SessionExpiresAtHeader))
	if err != nil || !expiresAt.Equal(fixture.clock.Now().Add(5*time.Minute).Truncate(time.Second)) {
		t.Fatalf("unexpected expires header %q (%v)", recorder.Header().Get(SessionExpiresAtHeader), err)
	}
	fixture.clock.Advance(4 * time.Minute)
	if again := fixture.do(http.MethodPost, "/recovery-codes", "", token); again.Code != http.StatusCreated {
		t.Fatalf("the renewed session must still be valid, got %d", again.Code)
	}
}

func TestSessionIdleForMoreThanFiveMinutesAnswers401Locked(t *testing.T) {
	fixture := newVaultFixture(t)
	secret, _ := fixture.configure(t)
	token := openSession(t, fixture, secret)

	fixture.clock.Advance(5*time.Minute + time.Second)

	recorder := fixture.do(http.MethodPost, "/recovery-codes", "", token)
	if recorder.Code != http.StatusUnauthorized || decodeBody(t, recorder)["reason"] != "locked" {
		t.Fatalf("unexpected %d %s", recorder.Code, recorder.Body.String())
	}
}

func TestLockEndpointEndsTheSessionWith204(t *testing.T) {
	fixture := newVaultFixture(t)
	secret, _ := fixture.configure(t)
	token := openSession(t, fixture, secret)

	lockRecorder := fixture.do(http.MethodPost, "/lock", "", token)
	afterLock := fixture.do(http.MethodPost, "/recovery-codes", "", token)

	if lockRecorder.Code != http.StatusNoContent || lockRecorder.Body.Len() != 0 {
		t.Fatalf("expected an empty 204, got %d %q", lockRecorder.Code, lockRecorder.Body.String())
	}
	if afterLock.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 after locking, got %d", afterLock.Code)
	}
}

func TestRecoveryCodesEndpointReturnsANewSetOfTen(t *testing.T) {
	fixture := newVaultFixture(t)
	secret, confirmation := fixture.configure(t)
	token := openSession(t, fixture, secret)

	recorder := fixture.do(http.MethodPost, "/recovery-codes", "", token)

	codes, _ := decodeBody(t, recorder)["recovery_codes"].([]any)
	if recorder.Code != http.StatusCreated || len(codes) != 10 || codes[0] == confirmation["recovery_codes"].([]any)[0] {
		t.Fatalf("unexpected response %d %s", recorder.Code, recorder.Body.String())
	}
}

func TestStatusEndpointContract(t *testing.T) {
	fixture := newVaultFixture(t)

	beforeSetup := decodeBody(t, fixture.do(http.MethodGet, "/status", "", ""))
	secret, _ := fixture.configure(t)
	token := openSession(t, fixture, secret)
	withoutSession := decodeBody(t, fixture.do(http.MethodGet, "/status", "", ""))
	withSession := decodeBody(t, fixture.do(http.MethodGet, "/status", "", token))

	if beforeSetup["configured"] != false || beforeSetup["unlocked"] != false {
		t.Fatalf("unexpected status before setup: %v", beforeSetup)
	}
	if withoutSession["configured"] != true || withoutSession["unlocked"] != false || withoutSession["session_expires_at"] != nil || withoutSession["locked_until"] != nil {
		t.Fatalf("unexpected status without session: %v", withoutSession)
	}
	if withSession["unlocked"] != true || withSession["session_expires_at"] == nil || withSession["locked_until"] != nil {
		t.Fatalf("unexpected status with session: %v", withSession)
	}
}
