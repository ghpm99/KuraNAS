package vault

import (
	"errors"
	"strings"
	"testing"
	"time"
)

type unlockFixture struct {
	service      *Service
	repository   *memoryRepository
	clock        *fakeClock
	notifier     *recordingNotifier
	secret       string
	recoveryCode []string
}

func newUnlockFixture(t *testing.T) *unlockFixture {
	t.Helper()
	service, repository, clock := newTestService(t)
	notifier := &recordingNotifier{}
	service.SetNotifier(notifier)
	secret, confirmation := configureVault(t, service, clock)
	clock.Advance(time.Minute)
	return &unlockFixture{service: service, repository: repository, clock: clock, notifier: notifier, secret: secret, recoveryCode: confirmation.RecoveryCodes}
}

func (f *unlockFixture) currentCode(t *testing.T) string {
	return authenticatorCode(t, f.secret, f.clock.Now())
}

func TestUnlockWithValidTotpCodeOpensASession(t *testing.T) {
	fixture := newUnlockFixture(t)

	session, err := fixture.service.Unlock(UnlockRequest{Code: fixture.currentCode(t)}, testSourceIP)

	if err != nil || session.SessionToken == "" {
		t.Fatalf("expected a session, got %+v (%v)", session, err)
	}
	if _, isValid := fixture.service.sessions.Peek(session.SessionToken); !isValid {
		t.Fatal("the returned token must be a valid session")
	}
}

func TestSameTotpCodeCannotBeUsedTwiceInTheSameStep(t *testing.T) {
	fixture := newUnlockFixture(t)
	code := fixture.currentCode(t)

	if _, err := fixture.service.Unlock(UnlockRequest{Code: code}, testSourceIP); err != nil {
		t.Fatal(err)
	}
	_, err := fixture.service.Unlock(UnlockRequest{Code: code}, testSourceIP)

	var invalidCode *InvalidCodeError
	if !errors.As(err, &invalidCode) {
		t.Fatalf("a replayed code must be rejected, got %v", err)
	}
}

func TestCodeFromThePreviousStepIsAcceptedOnceAndNotAfterwards(t *testing.T) {
	fixture := newUnlockFixture(t)
	previousStepCode := authenticatorCode(t, fixture.secret, fixture.clock.Now().Add(-30*time.Second))

	if _, err := fixture.service.Unlock(UnlockRequest{Code: previousStepCode}, testSourceIP); err != nil {
		t.Fatalf("one step of tolerance must be accepted: %v", err)
	}
	olderCode := authenticatorCode(t, fixture.secret, fixture.clock.Now().Add(-60*time.Second))
	if _, err := fixture.service.Unlock(UnlockRequest{Code: olderCode}, testSourceIP); err == nil {
		t.Fatal("a code from two steps ago must be rejected")
	}
}

func TestCodeUsedDuringSetupCannotBeReplayedToUnlock(t *testing.T) {
	service, _, clock := newTestService(t)
	setup, _ := service.StartSetup("")
	code := authenticatorCode(t, setup.Secret, clock.Now())
	if _, err := service.ConfirmSetup("", code, testSourceIP); err != nil {
		t.Fatal(err)
	}

	if _, err := service.Unlock(UnlockRequest{Code: code}, testSourceIP); err == nil {
		t.Fatal("the confirmation code must not unlock the vault")
	}
}

func TestInvalidCodesReportRemainingAttempts(t *testing.T) {
	fixture := newUnlockFixture(t)

	for expectedRemaining := 4; expectedRemaining >= 1; expectedRemaining-- {
		_, err := fixture.service.Unlock(UnlockRequest{Code: "000000"}, testSourceIP)
		var invalidCode *InvalidCodeError
		if !errors.As(err, &invalidCode) || invalidCode.RemainingAttempts != expectedRemaining {
			t.Fatalf("expected %d remaining, got %v", expectedRemaining, err)
		}
	}
}

func TestFifthInvalidCodeLocksForFiveMinutesAndNotifiesWithTheSourceIp(t *testing.T) {
	fixture := newUnlockFixture(t)
	for attempt := 0; attempt < 4; attempt++ {
		fixture.service.Unlock(UnlockRequest{Code: "000000"}, testSourceIP)
	}
	lockMoment := fixture.clock.Now()

	_, err := fixture.service.Unlock(UnlockRequest{Code: "000000"}, "10.1.2.3")

	var lockedOut *LockedOutError
	if !errors.As(err, &lockedOut) || !lockedOut.LockedUntil.Equal(lockMoment.Add(5*time.Minute)) {
		t.Fatalf("expected a 5 minute lockout, got %v", err)
	}
	if len(fixture.notifier.received) != 1 || !strings.Contains(fixture.notifier.received[0].Message, "10.1.2.3") {
		t.Fatalf("expected one notification with the source ip, got %+v", fixture.notifier.received)
	}
}

func TestLockoutRefusesEvenAValidCodeUntilItEnds(t *testing.T) {
	fixture := newUnlockFixture(t)
	for attempt := 0; attempt < 5; attempt++ {
		fixture.service.Unlock(UnlockRequest{Code: "000000"}, testSourceIP)
	}

	_, duringLockout := fixture.service.Unlock(UnlockRequest{Code: fixture.currentCode(t)}, testSourceIP)
	fixture.clock.Advance(5*time.Minute + time.Second)
	_, afterLockout := fixture.service.Unlock(UnlockRequest{Code: fixture.currentCode(t)}, testSourceIP)

	var lockedOut *LockedOutError
	if !errors.As(duringLockout, &lockedOut) {
		t.Fatalf("expected the lockout to hold, got %v", duringLockout)
	}
	if afterLockout != nil {
		t.Fatalf("expected unlock after the lockout, got %v", afterLockout)
	}
}

func TestSuccessfulUnlockResetsTheFailureCounter(t *testing.T) {
	fixture := newUnlockFixture(t)
	for attempt := 0; attempt < 4; attempt++ {
		fixture.service.Unlock(UnlockRequest{Code: "000000"}, testSourceIP)
	}
	if _, err := fixture.service.Unlock(UnlockRequest{Code: fixture.currentCode(t)}, testSourceIP); err != nil {
		t.Fatal(err)
	}

	_, err := fixture.service.Unlock(UnlockRequest{Code: "000000"}, testSourceIP)

	var invalidCode *InvalidCodeError
	if !errors.As(err, &invalidCode) || invalidCode.RemainingAttempts != 4 {
		t.Fatalf("the counter must restart after a success, got %v", err)
	}
}

func TestRecoveryCodeUnlocksOnceAndIsRefusedTheSecondTime(t *testing.T) {
	fixture := newUnlockFixture(t)
	recoveryCode := fixture.recoveryCode[3]

	if _, err := fixture.service.Unlock(UnlockRequest{RecoveryCode: recoveryCode}, testSourceIP); err != nil {
		t.Fatalf("a valid recovery code must unlock: %v", err)
	}
	_, err := fixture.service.Unlock(UnlockRequest{RecoveryCode: recoveryCode}, testSourceIP)

	var invalidCode *InvalidCodeError
	if !errors.As(err, &invalidCode) {
		t.Fatalf("a used recovery code must be refused, got %v", err)
	}
	if _, otherErr := fixture.service.Unlock(UnlockRequest{RecoveryCode: fixture.recoveryCode[4]}, testSourceIP); otherErr != nil {
		t.Fatalf("other codes must keep working: %v", otherErr)
	}
}

func TestInvalidRecoveryCodesCountTowardsTheLockout(t *testing.T) {
	fixture := newUnlockFixture(t)
	var lastErr error
	for attempt := 0; attempt < 5; attempt++ {
		_, lastErr = fixture.service.Unlock(UnlockRequest{RecoveryCode: "aaaa-bbbb"}, testSourceIP)
	}

	var lockedOut *LockedOutError
	if !errors.As(lastErr, &lockedOut) {
		t.Fatalf("expected a lockout, got %v", lastErr)
	}
}

func TestUnlockRequiresExactlyOneKindOfCode(t *testing.T) {
	fixture := newUnlockFixture(t)

	for _, request := range []UnlockRequest{{}, {Code: "123456", RecoveryCode: "aaaa-bbbb"}} {
		if _, err := fixture.service.Unlock(request, testSourceIP); !errors.Is(err, ErrInvalidRequest) {
			t.Fatalf("expected ErrInvalidRequest for %+v, got %v", request, err)
		}
	}
}

func TestUnlockBeforeConfiguringFails(t *testing.T) {
	service, _, _ := newTestService(t)

	if _, err := service.Unlock(UnlockRequest{Code: "123456"}, testSourceIP); !errors.Is(err, ErrNotConfigured) {
		t.Fatalf("expected ErrNotConfigured, got %v", err)
	}
}

func TestInvalidCodesDuringSetupConfirmationAlsoTriggerTheLockout(t *testing.T) {
	service, _, _ := newTestService(t)
	notifier := &recordingNotifier{}
	service.SetNotifier(notifier)
	service.StartSetup("")

	var lastErr error
	for attempt := 0; attempt < 5; attempt++ {
		_, lastErr = service.ConfirmSetup("", "000000", testSourceIP)
	}

	var lockedOut *LockedOutError
	if !errors.As(lastErr, &lockedOut) || len(notifier.received) != 1 {
		t.Fatalf("expected a lockout and a notification, got %v / %d", lastErr, len(notifier.received))
	}
}

func TestRegenerateRecoveryCodesInvalidatesTheOldSet(t *testing.T) {
	fixture := newUnlockFixture(t)

	regenerated, err := fixture.service.RegenerateRecoveryCodes()
	if err != nil || len(regenerated.RecoveryCodes) != 10 {
		t.Fatalf("expected 10 new codes, got %+v (%v)", regenerated, err)
	}

	if _, unlockErr := fixture.service.Unlock(UnlockRequest{RecoveryCode: fixture.recoveryCode[0]}, testSourceIP); unlockErr == nil {
		t.Fatal("the old recovery codes must stop working")
	}
	if _, unlockErr := fixture.service.Unlock(UnlockRequest{RecoveryCode: regenerated.RecoveryCodes[0]}, testSourceIP); unlockErr != nil {
		t.Fatalf("the new recovery codes must work: %v", unlockErr)
	}
}

func TestStatusReflectsConfigurationLockoutAndSession(t *testing.T) {
	fixture := newUnlockFixture(t)
	session, _ := fixture.service.Unlock(UnlockRequest{Code: fixture.currentCode(t)}, testSourceIP)

	withoutSession, _ := fixture.service.GetStatus("")
	withSession, _ := fixture.service.GetStatus(session.SessionToken)

	if !withoutSession.Configured || withoutSession.Unlocked || withoutSession.SessionExpiresAt != nil || withoutSession.LockedUntil != nil {
		t.Fatalf("unexpected status without session: %+v", withoutSession)
	}
	if !withSession.Unlocked || withSession.SessionExpiresAt == nil {
		t.Fatalf("unexpected status with session: %+v", withSession)
	}

	for attempt := 0; attempt < 5; attempt++ {
		fixture.service.Unlock(UnlockRequest{Code: "000000"}, testSourceIP)
	}
	lockedStatus, _ := fixture.service.GetStatus("")
	if lockedStatus.LockedUntil == nil {
		t.Fatal("status must report the lockout")
	}
}

func TestStatusBeforeConfigurationReportsNotConfigured(t *testing.T) {
	service, _, _ := newTestService(t)

	status, err := service.GetStatus("")

	if err != nil || status.Configured || status.Unlocked {
		t.Fatalf("unexpected status %+v (%v)", status, err)
	}
}

func TestLockEndsTheSessionImmediately(t *testing.T) {
	fixture := newUnlockFixture(t)
	session, _ := fixture.service.Unlock(UnlockRequest{Code: fixture.currentCode(t)}, testSourceIP)

	fixture.service.Lock(session.SessionToken)

	if _, err := fixture.service.RenewSession(session.SessionToken); !errors.Is(err, ErrSessionLocked) {
		t.Fatalf("expected ErrSessionLocked, got %v", err)
	}
}

func TestSessionIdleForMoreThanFiveMinutesIsRefused(t *testing.T) {
	fixture := newUnlockFixture(t)
	session, _ := fixture.service.Unlock(UnlockRequest{Code: fixture.currentCode(t)}, testSourceIP)

	fixture.clock.Advance(5*time.Minute + time.Second)

	if _, err := fixture.service.RenewSession(session.SessionToken); !errors.Is(err, ErrSessionLocked) {
		t.Fatalf("expected ErrSessionLocked, got %v", err)
	}
}
