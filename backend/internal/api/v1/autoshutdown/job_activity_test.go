package autoshutdown

import (
	"errors"
	"testing"
	"time"
)

func TestRunningJobActivityMapsJobTypeToReasonKey(t *testing.T) {
	cases := map[string]string{
		"backup_run":     postponedBackupKey,
		"tier_migration": postponedTierMigrationKey,
	}
	for jobType, expectedKey := range cases {
		activity := NewRunningJobActivity(&stubRepository{runningJobType: jobType, isJobRunning: true})

		reasonKey, isActive, err := activity.ActiveReasonKey(time.Now())

		if err != nil || !isActive || reasonKey != expectedKey {
			t.Fatalf("%s: got %q %v %v", jobType, reasonKey, isActive, err)
		}
	}
}

func TestRunningJobActivityInactiveWhenNothingRunsOrTypeUnknown(t *testing.T) {
	for _, repository := range []*stubRepository{{}, {runningJobType: "other", isJobRunning: true}} {
		_, isActive, err := NewRunningJobActivity(repository).ActiveReasonKey(time.Now())
		if err != nil || isActive {
			t.Fatalf("expected inactive, got %v %v", isActive, err)
		}
	}
}

func TestRunningJobActivityPropagatesRepositoryError(t *testing.T) {
	_, _, err := NewRunningJobActivity(&stubRepository{runningJobErr: errors.New("boom")}).ActiveReasonKey(time.Now())
	if err == nil {
		t.Fatal("expected the repository error")
	}
}

func TestIsEnabledReflectsSettings(t *testing.T) {
	isEnabled, err := NewService(&stubRepository{found: true, document: `{"enabled":true,"time":"03:00","grace_period_seconds":60}`}).IsEnabled()
	if err != nil || !isEnabled {
		t.Fatalf("expected enabled, got %v %v", isEnabled, err)
	}
	if _, err := NewService(&stubRepository{getErr: errors.New("boom")}).IsEnabled(); err == nil {
		t.Fatal("expected the load error")
	}
}
