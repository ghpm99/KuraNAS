package autoshutdown

import (
	"errors"
	"testing"
	"time"

	"nas-go/api/pkg/i18n"
)

type stubScheduleService struct {
	due        bool
	grace      int
	err        error
	calls      int
	isDisabled bool
	isInWindow bool

	lastFiredDay   string
	lastFiredErr   error
	lastFiredLoads int
	recordedDays   []string
	recordErr      error
}

func (s *stubScheduleService) IsEnabled() (bool, error) { return !s.isDisabled, nil }

func (s *stubScheduleService) DueNow(now time.Time) (DueShutdown, error) {
	s.calls++
	if s.err != nil {
		return DueShutdown{}, s.err
	}
	return DueShutdown{IsDue: s.due, IsInEvaluationWindow: s.due || s.isInWindow, Day: now.Format("2006-01-02"), ScheduledAt: now, GraceSeconds: s.grace}, nil
}

func (s *stubScheduleService) LastFiredDay() (string, error) {
	s.lastFiredLoads++
	return s.lastFiredDay, s.lastFiredErr
}

func (s *stubScheduleService) RecordFiredDay(day string) error {
	s.recordedDays = append(s.recordedDays, day)
	return s.recordErr
}

func mustTime(t *testing.T, value string) time.Time {
	t.Helper()
	parsed, err := time.Parse("2006-01-02 15:04", value)
	if err != nil {
		t.Fatalf("parse time: %v", err)
	}
	return parsed
}

type stubActivitySource struct {
	isActive bool
	err      error
}

func (s *stubActivitySource) ActiveReasonKey(now time.Time) (string, bool, error) {
	return postponedBackupKey, s.isActive, s.err
}

type schedulerHarness struct {
	scheduler              *Scheduler
	countdown              *Countdown
	now                    time.Time
	shutdownCalls          int
	notifyCalls            int
	postponedNotifications []string
	activity               *stubActivitySource
}

func newHarness(t *testing.T, service SchedulerInterface, startAt string) *schedulerHarness {
	t.Helper()
	harness := &schedulerHarness{countdown: NewCountdown(), now: mustTime(t, startAt)}
	harness.scheduler = NewScheduler(service, harness.countdown,
		func() error { harness.shutdownCalls++; return nil },
		func(graceSeconds int) { harness.notifyCalls++ },
		time.Minute,
	)
	harness.activity = &stubActivitySource{}
	harness.scheduler.WithActivitySources(harness.activity).WithPostponedNotifier(func(reasonText string) {
		harness.postponedNotifications = append(harness.postponedNotifications, reasonText)
	})
	clock := func() time.Time { return harness.now }
	harness.scheduler.nowFn = clock
	harness.countdown.nowFn = clock
	return harness
}

func (h *schedulerHarness) advance(duration time.Duration) {
	h.now = h.now.Add(duration)
	h.scheduler.tick()
}

func TestSchedulerEntersWarningAtScheduledTimeWithoutShuttingDown(t *testing.T) {
	harness := newHarness(t, &stubScheduleService{due: true, grace: 60}, "2026-06-15 03:00")

	harness.scheduler.tick()

	status := harness.countdown.Status()
	if status.State != "warning" || status.SecondsRemaining == nil || *status.SecondsRemaining != 60 {
		t.Fatalf("expected warning with 60s remaining, got %+v", status)
	}
	if harness.shutdownCalls != 0 || harness.notifyCalls != 1 {
		t.Fatalf("expected notify only, got shutdown=%d notify=%d", harness.shutdownCalls, harness.notifyCalls)
	}
}

func TestSchedulerDoesNotShutDownBeforeWarningEnds(t *testing.T) {
	harness := newHarness(t, &stubScheduleService{due: true, grace: 60}, "2026-06-15 03:00")
	harness.scheduler.tick()

	harness.advance(59 * time.Second)

	if harness.shutdownCalls != 0 || harness.countdown.Status().State != "warning" {
		t.Fatalf("expected still warning without shutdown, got shutdown=%d", harness.shutdownCalls)
	}
}

func TestSchedulerShutsDownOnceWhenWarningEnds(t *testing.T) {
	harness := newHarness(t, &stubScheduleService{due: true, grace: 60}, "2026-06-15 03:00")
	harness.scheduler.tick()

	harness.advance(60 * time.Second)
	harness.advance(time.Second)

	if harness.shutdownCalls != 1 || harness.countdown.Status().State != "idle" {
		t.Fatalf("expected one shutdown and idle, got shutdown=%d", harness.shutdownCalls)
	}
}

func TestSchedulerDoesNotShutDownWhenCancelledDuringWarning(t *testing.T) {
	harness := newHarness(t, &stubScheduleService{due: true, grace: 60}, "2026-06-15 03:00")
	harness.scheduler.tick()

	status, err := harness.countdown.CancelToday()
	harness.advance(2 * time.Minute)

	if err != nil || status.State != "idle" {
		t.Fatalf("expected cancel to succeed and go idle, got %+v %v", status, err)
	}
	if harness.shutdownCalls != 0 || harness.notifyCalls != 1 {
		t.Fatalf("expected no shutdown and no new warning, got shutdown=%d notify=%d", harness.shutdownCalls, harness.notifyCalls)
	}
}

func TestSchedulerShutsDownNextDayAfterCancellation(t *testing.T) {
	harness := newHarness(t, &stubScheduleService{due: true, grace: 60}, "2026-06-15 03:00")
	harness.scheduler.tick()
	if _, err := harness.countdown.CancelToday(); err != nil {
		t.Fatalf("cancel failed: %v", err)
	}

	harness.now = mustTime(t, "2026-06-16 03:00")
	harness.scheduler.tick()
	if harness.countdown.Status().State != "warning" {
		t.Fatalf("expected warning on the next day, got %+v", harness.countdown.Status())
	}
	harness.advance(61 * time.Second)

	if harness.shutdownCalls != 1 {
		t.Fatalf("expected the next day to shut down, got %d", harness.shutdownCalls)
	}
}

func TestCancelTodayWhenIdleReturnsNotInWarningPeriod(t *testing.T) {
	_, err := NewCountdown().CancelToday()
	if !errors.Is(err, ErrNotInWarningPeriod) {
		t.Fatalf("expected ErrNotInWarningPeriod, got %v", err)
	}
}

func TestSchedulerWarnsOncePerDay(t *testing.T) {
	harness := newHarness(t, &stubScheduleService{due: true, grace: 30}, "2026-06-15 03:00")

	harness.scheduler.tick()
	harness.scheduler.tick()

	if harness.notifyCalls != 1 {
		t.Fatalf("expected one warning, got %d", harness.notifyCalls)
	}
}

func TestSchedulerSkipsWhenNotDue(t *testing.T) {
	harness := newHarness(t, &stubScheduleService{due: false}, "2026-06-15 12:00")

	harness.scheduler.tick()

	if harness.shutdownCalls != 0 || harness.countdown.Status().State != "idle" {
		t.Fatalf("expected idle when not due, got shutdown=%d", harness.shutdownCalls)
	}
}

func TestSchedulerHandlesServiceError(t *testing.T) {
	harness := newHarness(t, &stubScheduleService{err: errors.New("boom")}, "2026-06-15 03:00")

	harness.scheduler.tick()

	if harness.shutdownCalls != 0 || harness.countdown.Status().State != "idle" {
		t.Fatalf("expected idle on service error, got shutdown=%d", harness.shutdownCalls)
	}
}

func TestSchedulerStartStop(t *testing.T) {
	service := &stubScheduleService{due: false}
	scheduler := NewScheduler(service, NewCountdown(), func() error { return nil }, nil, 10*time.Millisecond)
	scheduler.Start()
	time.Sleep(25 * time.Millisecond)
	scheduler.Stop()

	if service.calls == 0 {
		t.Fatal("expected the running scheduler to evaluate at least once")
	}
}

func TestNewSchedulerDefaults(t *testing.T) {
	scheduler := NewScheduler(&stubScheduleService{}, NewCountdown(), nil, nil, 0)
	if scheduler.shutdownFn == nil {
		t.Fatal("expected a default shutdownFn")
	}
	if scheduler.interval != DefaultCheckInterval {
		t.Fatalf("expected default interval, got %v", scheduler.interval)
	}
}

func TestSchedulerRunShutsDownWhenWarningTimerEnds(t *testing.T) {
	shutdownDone := make(chan struct{})
	countdown := NewCountdown()
	scheduler := NewScheduler(&stubScheduleService{due: true, grace: 1}, countdown,
		func() error { close(shutdownDone); return nil }, nil, 10*time.Millisecond)
	scheduler.Start()
	defer scheduler.Stop()

	select {
	case <-shutdownDone:
	case <-time.After(3 * time.Second):
		t.Fatal("expected the dedicated warning timer to trigger the shutdown")
	}
}

func TestSchedulerPostponesWhenDueAndBackupRunning(t *testing.T) {
	harness := newHarness(t, &stubScheduleService{due: true, grace: 60}, "2026-06-15 03:00")
	harness.activity.isActive = true

	harness.scheduler.tick()
	harness.scheduler.tick()

	status := harness.countdown.Status()
	if status.State != "postponed" || status.PostponedReason != i18n.GetMessage(postponedBackupKey) {
		t.Fatalf("expected postponed with translated reason, got %+v", status)
	}
	if harness.shutdownCalls != 0 || harness.notifyCalls != 0 || len(harness.postponedNotifications) != 1 {
		t.Fatalf("unexpected calls shutdown=%d notify=%d postponed=%d", harness.shutdownCalls, harness.notifyCalls, len(harness.postponedNotifications))
	}
}

func TestSchedulerOpensWarningWhenActivityEndsOutsideDueMinute(t *testing.T) {
	service := &stubScheduleService{due: true, grace: 60}
	harness := newHarness(t, service, "2026-06-15 03:00")
	harness.activity.isActive = true
	harness.scheduler.tick()

	service.due = false
	harness.activity.isActive = false
	harness.advance(10 * time.Minute)

	status := harness.countdown.Status()
	if status.State != "warning" || harness.notifyCalls != 1 || harness.shutdownCalls != 0 {
		t.Fatalf("expected a fresh warning, got %+v notify=%d shutdown=%d", status, harness.notifyCalls, harness.shutdownCalls)
	}
	harness.advance(61 * time.Second)
	if harness.shutdownCalls != 1 {
		t.Fatalf("expected shutdown after the warning, got %d", harness.shutdownCalls)
	}
}

func TestSchedulerPostponesWhenWarningEndsDuringActivity(t *testing.T) {
	service := &stubScheduleService{due: true, grace: 60}
	harness := newHarness(t, service, "2026-06-15 03:00")
	harness.scheduler.tick()

	service.due = false
	harness.activity.isActive = true
	harness.advance(61 * time.Second)

	if harness.shutdownCalls != 0 || harness.countdown.Status().State != "postponed" || len(harness.postponedNotifications) != 1 {
		t.Fatalf("expected postponement without shutdown, got shutdown=%d status=%+v", harness.shutdownCalls, harness.countdown.Status())
	}

	harness.activity.isActive = false
	harness.advance(time.Minute)
	if harness.countdown.Status().State != "warning" || harness.notifyCalls != 2 || harness.shutdownCalls != 0 {
		t.Fatalf("expected a new warning, got %+v notify=%d", harness.countdown.Status(), harness.notifyCalls)
	}
	harness.advance(61 * time.Second)
	if harness.shutdownCalls != 1 {
		t.Fatalf("expected shutdown after the new warning, got %d", harness.shutdownCalls)
	}
}

func TestSchedulerDropsPostponementOnDateChange(t *testing.T) {
	service := &stubScheduleService{due: true, grace: 60}
	harness := newHarness(t, service, "2026-06-15 02:00")
	harness.activity.isActive = true
	harness.scheduler.tick()

	service.due = false
	harness.activity.isActive = false
	harness.now = mustTime(t, "2026-06-16 10:00")
	harness.scheduler.tick()

	if harness.countdown.Status().State != "idle" || harness.notifyCalls != 0 || harness.shutdownCalls != 0 {
		t.Fatalf("expected the old postponement dropped, got %+v", harness.countdown.Status())
	}
}

func TestSchedulerDropsPostponementWhenDisabled(t *testing.T) {
	service := &stubScheduleService{due: true, grace: 60}
	harness := newHarness(t, service, "2026-06-15 03:00")
	harness.activity.isActive = true
	harness.scheduler.tick()

	service.due = false
	service.isDisabled = true
	harness.activity.isActive = false
	harness.advance(time.Minute)

	if harness.countdown.Status().State != "idle" || harness.notifyCalls != 0 {
		t.Fatalf("expected idle after disabling, got %+v", harness.countdown.Status())
	}
}

func TestSchedulerTreatsActivitySourceErrorAsInactive(t *testing.T) {
	harness := newHarness(t, &stubScheduleService{due: true, grace: 60}, "2026-06-15 03:00")
	harness.activity.err = errors.New("db down")
	harness.activity.isActive = true

	harness.scheduler.tick()
	harness.advance(61 * time.Second)

	if harness.shutdownCalls != 1 {
		t.Fatalf("expected shutdown to proceed on source error, got %d", harness.shutdownCalls)
	}
}

func TestSchedulerDoesNotFireWhenPersistedDayEqualsOccurrenceDay(t *testing.T) {
	service := &stubScheduleService{due: true, grace: 60, lastFiredDay: "2026-06-15"}
	harness := newHarness(t, service, "2026-06-15 03:00")

	harness.scheduler.tick()

	if harness.countdown.Status().State != "idle" || harness.notifyCalls != 0 || len(service.recordedDays) != 0 {
		t.Fatalf("expected no warning, got state=%s notify=%d recorded=%v", harness.countdown.Status().State, harness.notifyCalls, service.recordedDays)
	}
}

func TestSchedulerFiresWhenPersistedDayIsEarlier(t *testing.T) {
	service := &stubScheduleService{due: true, grace: 60, lastFiredDay: "2026-06-14"}
	harness := newHarness(t, service, "2026-06-15 03:00")

	harness.scheduler.tick()

	if harness.countdown.Status().State != "warning" {
		t.Fatalf("expected warning, got %s", harness.countdown.Status().State)
	}
}

func TestSchedulerRecordsFiredDayWhenWarningOpens(t *testing.T) {
	service := &stubScheduleService{due: true, grace: 60}
	harness := newHarness(t, service, "2026-06-15 03:00")

	harness.scheduler.tick()

	if len(service.recordedDays) != 1 || service.recordedDays[0] != "2026-06-15" {
		t.Fatalf("expected fired day recorded once, got %v", service.recordedDays)
	}
}

func TestSchedulerStillWarnsWhenRecordingFiredDayFails(t *testing.T) {
	service := &stubScheduleService{due: true, grace: 60, recordErr: errors.New("db down")}
	harness := newHarness(t, service, "2026-06-15 03:00")

	harness.scheduler.tick()

	if harness.countdown.Status().State != "warning" || harness.notifyCalls != 1 {
		t.Fatalf("expected warning despite record failure, got state=%s notify=%d", harness.countdown.Status().State, harness.notifyCalls)
	}
}

func TestSchedulerDoesNotFireWhileLoadingPersistedDayFails(t *testing.T) {
	service := &stubScheduleService{due: true, grace: 60, lastFiredErr: errors.New("db down")}
	harness := newHarness(t, service, "2026-06-15 03:00")

	harness.scheduler.tick()

	if harness.countdown.Status().State != "idle" || harness.notifyCalls != 0 {
		t.Fatalf("expected no warning when load fails, got state=%s", harness.countdown.Status().State)
	}

	service.lastFiredErr = nil
	harness.advance(time.Minute)

	if harness.countdown.Status().State != "warning" || harness.notifyCalls != 1 {
		t.Fatalf("expected warning on the next tick, got state=%s", harness.countdown.Status().State)
	}
}

func TestSchedulerLoadsPersistedDayOnlyOnce(t *testing.T) {
	service := &stubScheduleService{due: false}
	harness := newHarness(t, service, "2026-06-15 12:00")

	harness.scheduler.tick()
	harness.advance(time.Minute)

	if service.lastFiredLoads != 1 {
		t.Fatalf("expected one load, got %d", service.lastFiredLoads)
	}
}
