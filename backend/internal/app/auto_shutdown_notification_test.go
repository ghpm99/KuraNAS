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
