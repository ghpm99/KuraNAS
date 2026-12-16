package vault

import (
	"testing"
	"time"
)

func TestAttemptGuardLocksOnTheFifthConsecutiveFailure(t *testing.T) {
	clock := newFakeClock()
	guard := NewAttemptGuard(clock.Now)

	for expectedRemaining := 4; expectedRemaining >= 1; expectedRemaining-- {
		remaining, _, isLockedNow := guard.RegisterFailure()
		if remaining != expectedRemaining || isLockedNow {
			t.Fatalf("expected %d remaining without lockout, got %d (locked=%v)", expectedRemaining, remaining, isLockedNow)
		}
	}
	_, lockedUntil, isLockedNow := guard.RegisterFailure()

	if !isLockedNow || !lockedUntil.Equal(clock.Now().Add(5*time.Minute)) {
		t.Fatalf("expected a 5 minute lockout, got %v (locked=%v)", lockedUntil, isLockedNow)
	}
}

func TestAttemptGuardReleasesAfterTheLockoutAndRestartsTheCount(t *testing.T) {
	clock := newFakeClock()
	guard := NewAttemptGuard(clock.Now)
	for attempt := 0; attempt < 5; attempt++ {
		guard.RegisterFailure()
	}

	if _, isLocked := guard.LockedUntil(); !isLocked {
		t.Fatal("expected to be locked")
	}
	clock.Advance(5 * time.Minute)
	if _, isLocked := guard.LockedUntil(); isLocked {
		t.Fatal("expected the lockout to end")
	}
	if remaining, _, _ := guard.RegisterFailure(); remaining != 4 {
		t.Fatalf("expected the counter to restart, got %d remaining", remaining)
	}
}

func TestAttemptGuardResetClearsFailuresAndLockout(t *testing.T) {
	guard := NewAttemptGuard(newFakeClock().Now)
	for attempt := 0; attempt < 5; attempt++ {
		guard.RegisterFailure()
	}

	guard.Reset()

	if _, isLocked := guard.LockedUntil(); isLocked {
		t.Fatal("reset must clear the lockout")
	}
}

func TestAttemptGuardFailureWhileLockedDoesNotExtendNorNotifyAgain(t *testing.T) {
	clock := newFakeClock()
	guard := NewAttemptGuard(clock.Now)
	for attempt := 0; attempt < 5; attempt++ {
		guard.RegisterFailure()
	}
	lockedUntil, _ := guard.LockedUntil()

	_, activeUntil, isLockedNow := guard.RegisterFailure()

	if isLockedNow || !activeUntil.Equal(lockedUntil) {
		t.Fatal("a failure during the lockout must not start a new one")
	}
}
