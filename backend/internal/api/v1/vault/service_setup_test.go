package vault

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func newTestService(t *testing.T) (*Service, *memoryRepository, *fakeClock) {
	t.Helper()
	repository := newMemoryRepository()
	clock := newFakeClock()
	return NewServiceWithClock(repository, newTestSealer(t), clock.Now), repository, clock
}

func configureVault(t *testing.T, service *Service, clock *fakeClock) (secret string, confirmation ConfirmSetupDto) {
	t.Helper()
	setup, err := service.StartSetup("")
	if err != nil {
		t.Fatal(err)
	}
	confirmation, err = service.ConfirmSetup("", authenticatorCode(t, setup.Secret, clock.Now()), testSourceIP)
	if err != nil {
		t.Fatal(err)
	}
	return setup.Secret, confirmation
}

func TestStartSetupReturnsSecretUrlAndQrCode(t *testing.T) {
	service, repository, _ := newTestService(t)

	setup, err := service.StartSetup("")
	if err != nil {
		t.Fatal(err)
	}

	if setup.Secret == "" || setup.QrPngBase64 == "" {
		t.Fatalf("incomplete setup: %+v", setup)
	}
	for _, expected := range []string{"otpauth://totp/KuraNAS:Cofre", "secret=" + setup.Secret, "issuer=KuraNAS", "digits=6", "period=30"} {
		if !strings.Contains(setup.OtpauthURL, expected) {
			t.Fatalf("otpauth url %q lacks %q", setup.OtpauthURL, expected)
		}
	}
	stored, _ := repository.GetConfig()
	if strings.Contains(string(stored.PendingTotpSecretCiphertext), setup.Secret) {
		t.Fatal("the pending secret must be stored encrypted")
	}
}

func TestConfirmSetupReturnsTenRecoveryCodesAndASession(t *testing.T) {
	service, repository, clock := newTestService(t)

	_, confirmation := configureVault(t, service, clock)

	if len(confirmation.RecoveryCodes) != 10 || confirmation.SessionToken == "" {
		t.Fatalf("unexpected confirmation: %+v", confirmation)
	}
	for _, code := range confirmation.RecoveryCodes {
		if len(code) != 9 || code[4] != '-' {
			t.Fatalf("recovery code %q must look like xxxx-xxxx", code)
		}
	}
	stored, _ := repository.GetConfig()
	if !stored.IsConfigured() {
		t.Fatal("vault must be configured after confirmation")
	}
	if _, isValid := service.sessions.Peek(confirmation.SessionToken); !isValid {
		t.Fatal("confirmation must open a session")
	}
}

func TestRecoveryCodesAreStoredOnlyAsSaltedHashes(t *testing.T) {
	service, repository, clock := newTestService(t)
	_, confirmation := configureVault(t, service, clock)

	stored, _ := repository.ListUnusedRecoveryCodes()
	if len(stored) != 10 {
		t.Fatalf("expected 10 stored codes, got %d", len(stored))
	}
	for index, model := range stored {
		if strings.Contains(string(model.CodeHash), confirmation.RecoveryCodes[index]) || len(model.Salt) == 0 {
			t.Fatalf("code %d must be stored salted and hashed", index)
		}
	}
	if string(stored[0].Salt) == string(stored[1].Salt) {
		t.Fatal("each code needs its own salt")
	}
}

func TestConfirmSetupRejectsWrongCode(t *testing.T) {
	service, _, _ := newTestService(t)
	if _, err := service.StartSetup(""); err != nil {
		t.Fatal(err)
	}

	_, err := service.ConfirmSetup("", "000000", testSourceIP)

	var invalidCode *InvalidCodeError
	if !errors.As(err, &invalidCode) {
		t.Fatalf("expected InvalidCodeError, got %v", err)
	}
}

func TestConfirmSetupWithoutPendingSecretFails(t *testing.T) {
	service, _, _ := newTestService(t)

	if _, err := service.ConfirmSetup("", "123456", testSourceIP); !errors.Is(err, ErrNoPendingSetup) {
		t.Fatalf("expected ErrNoPendingSetup, got %v", err)
	}
}

func TestPendingSecretExpiresAfterTenMinutes(t *testing.T) {
	service, _, clock := newTestService(t)
	setup, _ := service.StartSetup("")
	validCode := authenticatorCode(t, setup.Secret, clock.Now())

	clock.Advance(10*time.Minute + time.Second)

	if _, err := service.ConfirmSetup("", validCode, testSourceIP); !errors.Is(err, ErrNoPendingSetup) {
		t.Fatalf("expected the pending secret to be discarded, got %v", err)
	}
}

func TestSetupIsRefusedWhenConfiguredWithoutSession(t *testing.T) {
	service, _, clock := newTestService(t)
	configureVault(t, service, clock)

	if _, err := service.StartSetup(""); !errors.Is(err, ErrAlreadyConfigured) {
		t.Fatalf("expected ErrAlreadyConfigured, got %v", err)
	}
	if _, err := service.StartSetup("invalid-token"); !errors.Is(err, ErrAlreadyConfigured) {
		t.Fatalf("expected ErrAlreadyConfigured for a bad token, got %v", err)
	}
}

func TestReconfigurationWithOpenSessionReplacesSecretAndRecoveryCodes(t *testing.T) {
	service, repository, clock := newTestService(t)
	_, firstConfirmation := configureVault(t, service, clock)
	clock.Advance(time.Minute)

	setup, err := service.StartSetup(firstConfirmation.SessionToken)
	if err != nil {
		t.Fatal(err)
	}
	secondConfirmation, err := service.ConfirmSetup(firstConfirmation.SessionToken, authenticatorCode(t, setup.Secret, clock.Now()), testSourceIP)
	if err != nil {
		t.Fatal(err)
	}

	stored, _ := repository.ListUnusedRecoveryCodes()
	if len(stored) != 10 || isRecoveryCodeMatch(stored[0], firstConfirmation.RecoveryCodes[0]) {
		t.Fatal("the previous recovery code set must be invalidated")
	}
	if !isRecoveryCodeMatch(stored[0], secondConfirmation.RecoveryCodes[0]) {
		t.Fatal("the new recovery code set must be stored")
	}
}

func TestPendingSetupDoesNotChangeTheActiveSecretUntilConfirmed(t *testing.T) {
	service, repository, clock := newTestService(t)
	_, confirmation := configureVault(t, service, clock)
	activeBefore, _ := repository.GetConfig()

	if _, err := service.StartSetup(confirmation.SessionToken); err != nil {
		t.Fatal(err)
	}

	activeAfter, _ := repository.GetConfig()
	if string(activeBefore.TotpSecretCiphertext) != string(activeAfter.TotpSecretCiphertext) {
		t.Fatal("the active secret must stay until the new one is confirmed")
	}
}
