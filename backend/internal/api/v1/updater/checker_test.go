package updater

import (
	"errors"
	"nas-go/api/internal/api/v1/notifications"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type countingCheckService struct {
	calls atomic.Int32
	err   error
}

func (s *countingCheckService) CheckForUpdate() (UpdateStatusDto, error) {
	s.calls.Add(1)
	return UpdateStatusDto{}, s.err
}

func waitForCalls(t *testing.T, service *countingCheckService, expected int32) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for service.calls.Load() < expected {
		if time.Now().After(deadline) {
			t.Fatalf("expected at least %d calls, got %d", expected, service.calls.Load())
		}
		time.Sleep(time.Millisecond)
	}
}

func TestUpdateCheckerChecksOnInitialDelayAndEveryInterval(t *testing.T) {
	service := &countingCheckService{}
	checker := NewUpdateChecker(service, 5*time.Millisecond, 0)
	checker.Start()
	waitForCalls(t, service, 3)
	checker.Stop()
}

func TestUpdateCheckerKeepsRunningAfterCheckError(t *testing.T) {
	service := &countingCheckService{err: errors.New("network down")}
	checker := NewUpdateChecker(service, 5*time.Millisecond, 0)
	checker.Start()
	waitForCalls(t, service, 3)
	checker.Stop()
}

func TestUpdateCheckerStopsBeforeInitialDelayElapses(t *testing.T) {
	service := &countingCheckService{}
	checker := NewUpdateChecker(service, time.Hour, time.Hour)
	checker.Start()
	checker.Stop()
	if service.calls.Load() != 0 {
		t.Fatalf("expected no checks, got %d", service.calls.Load())
	}
}

func TestNewUpdateCheckerAppliesDefaults(t *testing.T) {
	checker := NewUpdateChecker(&countingCheckService{}, 0, -1)
	if checker.interval != DefaultCheckInterval || checker.initialDelay != DefaultCheckInitialDelay {
		t.Fatalf("unexpected defaults: %v %v", checker.interval, checker.initialDelay)
	}
}

type periodicRecordingNotifier struct {
	mutex sync.Mutex
	dtos  []notifications.CreateNotificationDto
}

func (n *periodicRecordingNotifier) GroupOrCreate(dto notifications.CreateNotificationDto) (notifications.NotificationDto, error) {
	n.mutex.Lock()
	defer n.mutex.Unlock()
	n.dtos = append(n.dtos, dto)
	return notifications.NotificationDto{}, nil
}

func TestServiceNotifiesSameVersionOnlyOnce(t *testing.T) {
	notifier := &periodicRecordingNotifier{}
	service := NewService()
	service.SetNotifier(notifier)

	service.notifyUpdateAvailable("9.9.9")
	service.notifyUpdateAvailable("9.9.9")
	service.notifyUpdateAvailable("10.0.0")

	if len(notifier.dtos) != 2 {
		t.Fatalf("expected 2 notifications, got %d", len(notifier.dtos))
	}
}
