package autoshutdown

import (
	"errors"
	"testing"
	"time"
)

func checkerReturning(isActive bool, err error) UploadActivityChecker {
	return func(time.Time) (bool, error) { return isActive, err }
}

func TestUploadActivityInactiveWhenNoCheckerReportsActivity(t *testing.T) {
	source := NewUploadActivity(RecentUploadActivityWindow, checkerReturning(false, nil), checkerReturning(false, nil))

	_, isActive, err := source.ActiveReasonKey(time.Now())

	if isActive || err != nil {
		t.Fatalf("expected inactive without error, got active=%v err=%v", isActive, err)
	}
}

func TestUploadActivityActiveFromSecondChecker(t *testing.T) {
	source := NewUploadActivity(RecentUploadActivityWindow, checkerReturning(false, nil), checkerReturning(true, nil))

	reasonKey, isActive, err := source.ActiveReasonKey(time.Now())

	if !isActive || err != nil || reasonKey != "AUTO_SHUTDOWN_POSTPONED_UPLOAD" {
		t.Fatalf("expected upload reason, got key=%q active=%v err=%v", reasonKey, isActive, err)
	}
}

func TestUploadActivityActivityWinsOverCheckerError(t *testing.T) {
	source := NewUploadActivity(RecentUploadActivityWindow, checkerReturning(false, errors.New("disk")), checkerReturning(true, nil))

	_, isActive, err := source.ActiveReasonKey(time.Now())

	if !isActive || err != nil {
		t.Fatalf("expected active without error, got active=%v err=%v", isActive, err)
	}
}

func TestUploadActivityReturnsErrorWhenNothingIsActive(t *testing.T) {
	checkerError := errors.New("disk")
	source := NewUploadActivity(RecentUploadActivityWindow, checkerReturning(false, checkerError), checkerReturning(false, nil))

	_, isActive, err := source.ActiveReasonKey(time.Now())

	if isActive || !errors.Is(err, checkerError) {
		t.Fatalf("expected the checker error, got active=%v err=%v", isActive, err)
	}
}

func TestUploadActivityAppliesWindowToCheckers(t *testing.T) {
	now := time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC)
	var receivedSince time.Time
	source := NewUploadActivity(RecentUploadActivityWindow, func(since time.Time) (bool, error) {
		receivedSince = since
		return false, nil
	})

	source.ActiveReasonKey(now)

	if !receivedSince.Equal(now.Add(-2 * time.Minute)) {
		t.Fatalf("expected since=now-2min, got %v", receivedSince)
	}
}
