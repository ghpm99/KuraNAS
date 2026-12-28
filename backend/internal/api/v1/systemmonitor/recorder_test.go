package systemmonitor

import (
	"errors"
	"testing"
	"time"

	"nas-go/api/internal/api/v1/notifications"
)

func TestRecorderKeepsTheIncidentWhileTheDatabaseIsDown(t *testing.T) {
	fixture := newRecorderFixture(t)
	fixture.repository.setDown(true)
	startedAt := fixture.clock.now()
	fixture.recorder.Open(KindLinkDown, "eth0", startedAt, Evidence{ObservedAt: startedAt, Description: "link lost"})
	fixture.recorder.Flush()
	fixture.recorder.Close(KindLinkDown, "eth0", startedAt.Add(15*time.Second))
	fixture.recorder.Flush()
	if saved := fixture.repository.saved(KindLinkDown); len(saved) != 0 {
		t.Fatalf("nothing should be saved yet, got %d", len(saved))
	}

	fixture.repository.setDown(false)
	fixture.recorder.Flush()

	saved := fixture.repository.saved(KindLinkDown)
	if len(saved) != 1 || len(saved[0].evidence) != 1 {
		t.Fatalf("expected one incident with one evidence, got %+v", saved)
	}
	if !saved[0].incident.StartedAt.Equal(startedAt) || saved[0].incident.EndedAt.Sub(startedAt) != 15*time.Second {
		t.Fatalf("original times were lost: %+v", saved[0].incident)
	}
}

func TestRecorderOpensTheSameIncidentOnlyOnce(t *testing.T) {
	fixture := newRecorderFixture(t)
	fixture.recorder.Open(KindVolumeMissing, "Fotos", testEpoch)
	fixture.recorder.Open(KindVolumeMissing, "Fotos", testEpoch.Add(time.Minute))
	fixture.recorder.Close(KindVolumeMissing, "Videos", testEpoch)
	fixture.recorder.Flush()

	if saved := fixture.repository.saved(KindVolumeMissing); len(saved) != 1 || saved[0].incident.EndedAt != nil {
		t.Fatalf("expected a single ongoing incident, got %+v", saved)
	}
}

func TestRecorderJoinsTenSlowAnswersOfTheSameRoute(t *testing.T) {
	fixture := newRecorderFixture(t)
	for repetition := range 10 {
		startedAt := testEpoch.Add(time.Duration(repetition) * 20 * time.Second)
		fixture.recorder.RecordRepeatable(KindSlowRequest, "GET /files", startedAt, startedAt.Add(3*time.Second))
	}
	muchLater := testEpoch.Add(time.Hour)
	fixture.recorder.RecordRepeatable(KindSlowRequest, "GET /files", muchLater, muchLater.Add(2*time.Second))
	fixture.recorder.Flush()

	saved := fixture.repository.saved(KindSlowRequest)
	if len(saved) != 2 {
		t.Fatalf("expected two incidents, got %d", len(saved))
	}
	if saved[0].incident.OccurrenceCount != 10 || saved[0].incident.PeakDuration != 3*time.Second {
		t.Fatalf("unexpected grouping: %+v", saved[0].incident)
	}
	if len(fixture.notifier.sent) != 0 {
		t.Fatal("slowness must not notify")
	}
}

func TestFiveNetworkDropsInOneHourSendOneNotification(t *testing.T) {
	fixture := newRecorderFixture(t)
	for range 5 {
		startedAt := fixture.clock.advance(5 * time.Minute)
		fixture.recorder.Open(KindLinkDown, "eth0", startedAt)
		fixture.recorder.Close(KindLinkDown, "eth0", startedAt.Add(10*time.Second))
		fixture.recorder.Flush()
	}

	if saved := fixture.repository.saved(KindLinkDown); len(saved) != 5 {
		t.Fatalf("expected five incidents, got %d", len(saved))
	}
	if len(fixture.notifier.sent) != 1 {
		t.Fatalf("expected one notification, got %d", len(fixture.notifier.sent))
	}
	if target := fixture.notifier.sent[0].Target; target == nil || *target != *notifications.ScreenTargetOrNil(notifications.NotificationScreenSystemMonitor) {
		t.Fatalf("notification must lead to the monitor, got %+v", target)
	}
}

func TestCriticalIncidentsNotifyRightAwayButOldOnesDoNot(t *testing.T) {
	fixture := newRecorderFixture(t)
	weekAgo := testEpoch.Add(-6 * 24 * time.Hour)
	fixture.recorder.RecordRepeatable(KindDiskError, `\Device\Harddisk1`, weekAgo, weekAgo)
	fixture.recorder.Flush()
	if len(fixture.notifier.sent) != 0 {
		t.Fatal("an old event must not notify")
	}

	fixture.recorder.RecordRepeatable(KindDiskError, `\Device\Harddisk1`, testEpoch, testEpoch)
	fixture.recorder.Flush()
	if len(fixture.notifier.sent) != 1 || fixture.notifier.sent[0].Type != string(notifications.NotificationTypeError) {
		t.Fatalf("expected one error notification, got %+v", fixture.notifier.sent)
	}
}

func TestRecorderRetriesAFailedNotificationWithoutSavingTwice(t *testing.T) {
	fixture := newRecorderFixture(t)
	fixture.notifier.err = errors.New("notifications unavailable")
	fixture.recorder.RecordFinished(KindUnexpectedShutdown, "", testEpoch, testEpoch, Evidence{Description: "no shutdown"})
	fixture.recorder.Flush()
	fixture.notifier.err = nil
	fixture.recorder.Flush()

	if saved := fixture.repository.saved(KindUnexpectedShutdown); len(saved) != 1 || len(saved[0].evidence) != 1 {
		t.Fatalf("incident should be saved once, got %+v", saved)
	}
	if len(fixture.notifier.sent) != 1 {
		t.Fatalf("notification should be retried, got %d", len(fixture.notifier.sent))
	}
}

func TestRecorderKnowsWhichIntervalsWereFrozen(t *testing.T) {
	fixture := newRecorderFixture(t)
	if fixture.recorder.WasFrozenDuring(testEpoch, testEpoch.Add(time.Hour)) {
		t.Fatal("no freeze was recorded")
	}
	fixture.recorder.RecordFinished(KindFreeze, "", testEpoch, testEpoch.Add(10*time.Second))
	if !fixture.recorder.WasFrozenDuring(testEpoch.Add(5*time.Second), testEpoch.Add(20*time.Second)) {
		t.Fatal("overlapping interval should be frozen")
	}
	if fixture.recorder.WasFrozenDuring(testEpoch.Add(11*time.Second), testEpoch.Add(20*time.Second)) {
		t.Fatal("interval after the freeze should not be frozen")
	}
}
