package autoshutdown

import (
	"errors"
	"io"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"nas-go/api/pkg/applog"
)

type fakeRunRecorder struct {
	mutex     sync.Mutex
	records   []RunRecord
	err       error
	callOrder *[]string
}

func (f *fakeRunRecorder) RecordRun(record RunRecord) error {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.records = append(f.records, record)
	if f.callOrder != nil {
		*f.callOrder = append(*f.callOrder, "record:"+record.Outcome)
	}
	return f.err
}

func (f *fakeRunRecorder) outcomes() []string {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	outcomes := make([]string, 0, len(f.records))
	for _, record := range f.records {
		outcomes = append(outcomes, record.Outcome)
	}
	return outcomes
}

type lockedLogBuffer struct {
	mutex sync.Mutex
	text  strings.Builder
}

func (b *lockedLogBuffer) Write(payload []byte) (int, error) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	return b.text.Write(payload)
}

func (b *lockedLogBuffer) String() string {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	return b.text.String()
}

func captureLog(t *testing.T) *lockedLogBuffer {
	t.Helper()
	buffer := &lockedLogBuffer{}
	applog.Setup(applog.Options{Writer: buffer, Level: slog.LevelDebug})
	t.Cleanup(func() { applog.Setup(applog.Options{Writer: io.Discard, Level: slog.LevelInfo}) })
	return buffer
}

func newRecordingHarness(t *testing.T, service SchedulerInterface) (*schedulerHarness, *fakeRunRecorder) {
	t.Helper()
	harness := newHarness(t, service, "2026-06-15 03:00")
	recorder := &fakeRunRecorder{}
	harness.scheduler.WithRunRecorder(recorder)
	return harness, recorder
}

func TestSchedulerRecordsShutdownIssuedForTheOccurrence(t *testing.T) {
	harness, recorder := newRecordingHarness(t, &stubScheduleService{due: true, grace: 60})
	harness.scheduler.tick()

	harness.advance(61 * time.Second)

	if len(recorder.records) != 1 {
		t.Fatalf("expected one record, got %v", recorder.outcomes())
	}
	record := recorder.records[0]
	if record.Outcome != recordedShutdownIssued || record.Occurrence.Day != "2026-06-15" || record.IssuedAt == nil || !record.IssuedAt.Equal(harness.now) {
		t.Fatalf("unexpected record %+v", record)
	}
}

func TestSchedulerRecordsShutdownIssuedBeforeCallingShutdown(t *testing.T) {
	callOrder := []string{}
	harness := newHarness(t, &stubScheduleService{due: true, grace: 30}, "2026-06-15 03:00")
	recorder := &fakeRunRecorder{callOrder: &callOrder}
	harness.scheduler.WithRunRecorder(recorder)
	harness.scheduler.shutdownFn = func() error {
		callOrder = append(callOrder, "shutdown")
		return nil
	}
	harness.scheduler.tick()

	harness.advance(31 * time.Second)

	if strings.Join(callOrder, ",") != "record:shutdown_issued,shutdown" {
		t.Fatalf("unexpected order %v", callOrder)
	}
}

func TestSchedulerRecordsCommandFailedWhenShutdownReturnsError(t *testing.T) {
	harness, recorder := newRecordingHarness(t, &stubScheduleService{due: true, grace: 30})
	harness.scheduler.shutdownFn = func() error { return errors.New("access denied") }
	harness.scheduler.tick()

	harness.advance(31 * time.Second)

	outcomes := recorder.outcomes()
	if len(outcomes) != 2 || outcomes[0] != recordedShutdownIssued || outcomes[1] != recordedCommandFailed {
		t.Fatalf("unexpected outcomes %v", outcomes)
	}
	if recorder.records[1].Occurrence.Day != "2026-06-15" {
		t.Fatalf("unexpected occurrence %+v", recorder.records[1].Occurrence)
	}
}

func TestSchedulerRecordsPostponedOnceWhileTheReasonIsUnchanged(t *testing.T) {
	harness, recorder := newRecordingHarness(t, &stubScheduleService{due: true, grace: 60})
	harness.activity.isActive = true

	harness.scheduler.tick()
	harness.advance(time.Minute)
	harness.advance(time.Minute)

	if outcomes := recorder.outcomes(); len(outcomes) != 1 || outcomes[0] != recordedPostponed {
		t.Fatalf("expected a single postponed record, got %v", outcomes)
	}
	record := recorder.records[0]
	if record.ReasonKey != postponedBackupKey || record.Occurrence.Day != "2026-06-15" {
		t.Fatalf("unexpected record %+v", record)
	}
}

func TestSchedulerRecordsPostponedWhenWarningEndsDuringActivity(t *testing.T) {
	harness, recorder := newRecordingHarness(t, &stubScheduleService{due: true, grace: 60})
	harness.scheduler.tick()
	harness.activity.isActive = true

	harness.advance(61 * time.Second)

	if outcomes := recorder.outcomes(); len(outcomes) != 1 || outcomes[0] != recordedPostponed || harness.shutdownCalls != 0 {
		t.Fatalf("expected postponed only, got %v shutdown=%d", outcomes, harness.shutdownCalls)
	}
}

func TestSchedulerRecordsShutdownIssuedAfterPostponementEnds(t *testing.T) {
	harness, recorder := newRecordingHarness(t, &stubScheduleService{due: true, grace: 30})
	harness.activity.isActive = true
	harness.scheduler.tick()
	harness.activity.isActive = false

	harness.advance(time.Minute)
	harness.advance(31 * time.Second)

	outcomes := recorder.outcomes()
	if len(outcomes) != 2 || outcomes[0] != recordedPostponed || outcomes[1] != recordedShutdownIssued {
		t.Fatalf("unexpected outcomes %v", outcomes)
	}
}

func TestSchedulerRecordsCancelledForTheOccurrenceInWarning(t *testing.T) {
	harness, recorder := newRecordingHarness(t, &stubScheduleService{due: true, grace: 60})
	harness.scheduler.tick()

	if _, err := harness.countdown.CancelToday(); err != nil {
		t.Fatal(err)
	}

	if len(recorder.records) != 1 {
		t.Fatalf("expected one record, got %v", recorder.outcomes())
	}
	record := recorder.records[0]
	if record.Outcome != recordedCancelled || record.Occurrence.Day != "2026-06-15" || !record.Occurrence.ScheduledAt.Equal(harness.now) {
		t.Fatalf("unexpected record %+v", record)
	}
}

func TestSchedulerDoesNotRecordCancelledWhenCancelIsRejected(t *testing.T) {
	harness, recorder := newRecordingHarness(t, &stubScheduleService{})

	if _, err := harness.countdown.CancelToday(); !errors.Is(err, ErrNotInWarningPeriod) {
		t.Fatalf("expected ErrNotInWarningPeriod, got %v", err)
	}

	if len(recorder.records) != 0 {
		t.Fatalf("expected no record, got %v", recorder.outcomes())
	}
}

func TestSchedulerStillShutsDownWhenRecordingFails(t *testing.T) {
	harness, recorder := newRecordingHarness(t, &stubScheduleService{due: true, grace: 30})
	recorder.err = errors.New("db down")
	harness.scheduler.tick()

	harness.advance(31 * time.Second)

	if harness.shutdownCalls != 1 {
		t.Fatalf("expected the shutdown despite the recording failure, got %d", harness.shutdownCalls)
	}
}

func TestSchedulerLogsEvaluationNearTheScheduledTime(t *testing.T) {
	buffer := captureLog(t)
	harness := newHarness(t, &stubScheduleService{due: true, grace: 60}, "2026-06-15 03:00")

	harness.scheduler.tick()

	logged := buffer.String()
	for _, expected := range []string{"autoshutdown: evaluated", "day=2026-06-15", "is_due=true"} {
		if !strings.Contains(logged, expected) {
			t.Fatalf("expected %q in log, got %s", expected, logged)
		}
	}
	if strings.Contains(logged, "not_fired_reason") {
		t.Fatalf("a firing evaluation must not carry a not-fired reason: %s", logged)
	}
}

func TestSchedulerLogsWhyItDidNotFire(t *testing.T) {
	cases := []struct {
		name           string
		service        *stubScheduleService
		lastFiredDay   string
		expectedReason string
	}{
		{"before the scheduled time", &stubScheduleService{isInWindow: true}, "", "not_fired_reason=before_scheduled_time"},
		{"already fired for the day", &stubScheduleService{due: true, grace: 60}, "2026-06-15", "not_fired_reason=already_fired"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			buffer := captureLog(t)
			testCase.service.lastFiredDay = testCase.lastFiredDay
			harness := newHarness(t, testCase.service, "2026-06-15 03:00")

			harness.scheduler.tick()

			if !strings.Contains(buffer.String(), testCase.expectedReason) {
				t.Fatalf("expected %q in log, got %s", testCase.expectedReason, buffer.String())
			}
		})
	}
}

func TestSchedulerDoesNotLogEvaluationOutsideTheWindow(t *testing.T) {
	buffer := captureLog(t)
	harness := newHarness(t, &stubScheduleService{}, "2026-06-15 12:00")

	harness.scheduler.tick()

	if strings.Contains(buffer.String(), "autoshutdown: evaluated") {
		t.Fatalf("unexpected evaluation log: %s", buffer.String())
	}
}

type blockingScheduleService struct {
	stubScheduleService
	release chan struct{}
}

func (b *blockingScheduleService) DueNow(now time.Time) (DueShutdown, error) {
	<-b.release
	return DueShutdown{}, nil
}

func TestSchedulerWatchdogLogsWhenTheEvaluationBlocks(t *testing.T) {
	buffer := captureLog(t)
	service := &blockingScheduleService{release: make(chan struct{})}
	harness := newHarness(t, service, "2026-06-15 03:00")
	harness.scheduler.tickTimeout = 20 * time.Millisecond
	finished := make(chan struct{})

	go func() {
		harness.scheduler.tickWatchingForBlock()
		close(finished)
	}()

	deadline := time.Now().Add(2 * time.Second)
	for !strings.Contains(buffer.String(), "autoshutdown: evaluation blocked") && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	close(service.release)
	<-finished

	if strings.Count(buffer.String(), "autoshutdown: evaluation blocked") != 1 {
		t.Fatalf("expected exactly one blocked log, got %s", buffer.String())
	}
}

func TestSchedulerWatchdogStaysSilentWhenTheEvaluationFinishesInTime(t *testing.T) {
	buffer := captureLog(t)
	harness := newHarness(t, &stubScheduleService{}, "2026-06-15 12:00")
	harness.scheduler.tickTimeout = 30 * time.Millisecond

	harness.scheduler.tickWatchingForBlock()
	time.Sleep(80 * time.Millisecond)

	if strings.Contains(buffer.String(), "evaluation blocked") {
		t.Fatalf("unexpected blocked log: %s", buffer.String())
	}
}
