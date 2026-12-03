package trash

import (
	"errors"
	"nas-go/api/internal/api/v1/notifications"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestPurgerRemovesExpiredItemsOnSchedule(t *testing.T) {
	s, repo, _, root := newTrashServiceForTest(t)

	expired := filepath.Join(root, "velho.txt")
	writeFile(t, expired, "velho")
	if err := s.MoveToTrash(expired, 1); err != nil {
		t.Fatalf("MoveToTrash: %v", err)
	}
	aged := repo.items[1]
	aged.DeletedAt = time.Now().AddDate(0, 0, -(DefaultRetentionDays + 1))
	repo.items[1] = aged
	trashPath := aged.TrashPath

	purger := NewPurger(s, 50*time.Millisecond)
	purger.Start()
	t.Cleanup(purger.Stop)

	deadline := time.Now().Add(2 * time.Second)
	for {
		if items, _ := repo.GetAllItems(); len(items) == 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("purger did not remove the expired item in time")
		}
		time.Sleep(10 * time.Millisecond)
	}

	if _, err := os.Stat(trashPath); !os.IsNotExist(err) {
		t.Fatalf("expired bytes must be gone from disk, stat err=%v", err)
	}
}

func TestPurgerStopTerminatesLoop(t *testing.T) {
	s, _, _, _ := newTrashServiceForTest(t)

	purger := NewPurger(s, 0) // 0 falls back to the default interval
	if purger.interval != DefaultPurgeInterval {
		t.Fatalf("expected default interval, got %v", purger.interval)
	}
	purger.Start()

	done := make(chan struct{})
	go func() {
		purger.Stop()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatalf("Stop did not return")
	}
}

type purgeServiceStub struct {
	ServiceInterface
	outcome PurgeOutcome
	err     error
}

func (stub purgeServiceStub) PurgeExpired() (PurgeOutcome, error) {
	return stub.outcome, stub.err
}

type recordingNotifier struct {
	received []notifications.CreateNotificationDto
}

func (notifier *recordingNotifier) GroupOrCreate(dto notifications.CreateNotificationDto) (notifications.NotificationDto, error) {
	notifier.received = append(notifier.received, dto)
	return notifications.NotificationDto{}, nil
}

func TestPurgerFailureRaisesErrorNotificationWithTrashTargetAndNoRawError(t *testing.T) {
	notifier := &recordingNotifier{}
	purger := NewPurger(purgeServiceStub{err: errors.New("disk /srv/secret/path exploded")}, time.Hour)
	purger.SetNotifier(notifier)

	purger.purge()

	if len(notifier.received) != 1 {
		t.Fatalf("expected one notification, got %d", len(notifier.received))
	}
	raised := notifier.received[0]
	if raised.Type != string(notifications.NotificationTypeError) {
		t.Fatalf("expected error type, got %s", raised.Type)
	}
	if strings.Contains(raised.Message, "exploded") || strings.Contains(raised.Message, "/srv") {
		t.Fatalf("message leaked raw error: %s", raised.Message)
	}
	expectedTarget := notifications.ScreenTargetOrNil(notifications.NotificationScreenTrash)
	if raised.Target == nil || *raised.Target != *expectedTarget {
		t.Fatalf("expected trash screen target, got %+v", raised.Target)
	}
}

func TestPurgerSuccessRaisesNoNotification(t *testing.T) {
	notifier := &recordingNotifier{}
	purger := NewPurger(purgeServiceStub{outcome: PurgeOutcome{Purged: 2}}, time.Hour)
	purger.SetNotifier(notifier)

	purger.purge()

	if len(notifier.received) != 0 {
		t.Fatalf("expected no notification, got %d", len(notifier.received))
	}
}
