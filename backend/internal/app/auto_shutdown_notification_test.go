package app

import (
	"testing"

	"nas-go/api/internal/api/v1/notifications"
)

func TestAutoShutdownWarningNotificationTargetsAutoShutdownScreen(t *testing.T) {
	warning := autoShutdownWarningNotification(60)
	expected, err := notifications.NewScreenTarget(notifications.NotificationScreenAutoShutdown)
	if err != nil {
		t.Fatalf("build expected target: %v", err)
	}
	if warning.Target == nil || *warning.Target != expected {
		t.Fatalf("expected auto_shutdown screen target, got %v", warning.Target)
	}
	if warning.GroupKey != "auto_shutdown" {
		t.Fatalf("unexpected group key %q", warning.GroupKey)
	}
}

func TestAutoShutdownPostponedNotificationSharesGroupAndTarget(t *testing.T) {
	postponed := autoShutdownPostponedNotification("backup running")
	warning := autoShutdownWarningNotification(60)

	if postponed.GroupKey != warning.GroupKey || postponed.Title != warning.Title {
		t.Fatalf("expected same group and title, got %q %q", postponed.GroupKey, postponed.Title)
	}
	if postponed.Target == nil || *postponed.Target != *warning.Target {
		t.Fatalf("expected the warning target, got %v", postponed.Target)
	}
}
