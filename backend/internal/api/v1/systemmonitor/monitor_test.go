package systemmonitor

import (
	"testing"
	"time"

	"nas-go/api/pkg/applog"
)

func newTestMonitor(repository *memoryRepository, logReader SystemLogReaderInterface) *Monitor {
	probe := &scriptedProbe{interfaceName: "eth0", isLinkUp: true, isGatewayUp: true}
	return newMonitor(repository, &memoryNotifier{}, probe, logReader, time.Now)
}

func waitUntil(t *testing.T, description string, isDone func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !isDone() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for: %s", description)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestMonitorTellsACleanStopFromACrash(t *testing.T) {
	repository := newMemoryRepository()
	first := newTestMonitor(repository, nil)
	first.Start()
	first.Stop()
	first.Stop()

	second := newTestMonitor(repository, nil)
	second.Start()
	second.cancel()
	second.running.Wait()
	second.recorder.Flush()
	if saved := repository.saved(KindUnexpectedShutdown); len(saved) != 0 {
		t.Fatalf("a clean stop is not a crash, got %d", len(saved))
	}

	lastAliveAt := repository.state.LastAliveAt
	third := newTestMonitor(repository, nil)
	third.Start()
	third.Stop()
	saved := repository.saved(KindUnexpectedShutdown)
	if len(saved) != 1 || !saved[0].incident.StartedAt.Equal(lastAliveAt) {
		t.Fatalf("expected one unexpected shutdown at the last sign of life, got %+v", saved)
	}
}

func TestMonitorStartsWithTheDatabaseDown(t *testing.T) {
	repository := newMemoryRepository()
	repository.setDown(true)
	monitor := newTestMonitor(repository, nil)
	monitor.Start()
	monitor.Stop()
}

func TestMonitorRecordsLoggedDiskErrorsAndReadsTheSystemLog(t *testing.T) {
	repository := newMemoryRepository()
	events, err := parseWindowsLog([]byte(windowsLogSample))
	if err != nil {
		t.Fatal(err)
	}
	monitor := newTestMonitor(repository, &scriptedLogReader{events: events})
	monitor.Start()
	defer monitor.Stop()
	waitUntil(t, "system log incident", func() bool { return len(repository.saved(KindDiskError)) == 1 })

	applog.NotifyErrorObserver(&pathFailure{code: diskFailureCode(t)})
	monitor.ObserveRoots(nil, nil)
	if reason := monitor.sources.unavailableReason(sourceSystemLog); reason != "" {
		waitUntil(t, "system log source", func() bool { return monitor.sources.unavailableReason(sourceSystemLog) == "" })
	}
}

type pathFailure struct{ code error }

func (failure *pathFailure) Error() string { return "read failed" }
func (failure *pathFailure) Unwrap() error { return failure.code }

func TestMonitorDoesNotMistakeASuspensionForAFreeze(t *testing.T) {
	resumedAt := time.Now()
	for _, wasSuspended := range []bool{true, false} {
		repository := newMemoryRepository()
		monitor := newTestMonitor(repository, &scriptedLogReader{wasSuspended: wasSuspended})
		monitor.recordFreeze(resumedAt.Add(-10*time.Second), resumedAt)
		if wasSuspended {
			time.Sleep(50 * time.Millisecond)
			monitor.recorder.Flush()
			if len(repository.saved(KindFreeze)) != 0 {
				t.Fatal("a suspension is not a freeze")
			}
			continue
		}
		waitUntil(t, "freeze incident", func() bool {
			monitor.recorder.Flush()
			return len(repository.saved(KindFreeze)) == 1
		})
	}
}

func TestDetectorPanicTurnsOnlyItsSourceOff(t *testing.T) {
	monitor := newTestMonitor(newMemoryRepository(), nil)
	monitor.sources.markAvailable(sourceNetworkLink)
	monitor.sources.markAvailable(sourceGateway)
	monitor.runDetector("broken", sourceNetworkLink, func() { panic("boom") })
	monitor.running.Wait()
	if monitor.sources.unavailableReason(sourceNetworkLink) == "" || monitor.sources.unavailableReason(sourceGateway) != "" {
		t.Fatal("only the broken source should be unavailable")
	}
}

func TestHeartbeatStopsWithoutReportingAFreeze(t *testing.T) {
	stop := make(chan struct{})
	finished := make(chan struct{})
	go func() {
		watchHeartbeat(stop, func(time.Time, time.Time) { t.Error("unexpected freeze") })
		close(finished)
	}()
	time.Sleep(1100 * time.Millisecond)
	close(stop)
	<-finished
	if evidence := freezeEvidence(testEpoch, testEpoch.Add(10*time.Second)); !evidence.ObservedAt.Equal(testEpoch.Add(10 * time.Second)) {
		t.Fatalf("unexpected evidence %+v", evidence)
	}
}
