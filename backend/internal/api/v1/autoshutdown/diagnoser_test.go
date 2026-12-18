package autoshutdown

import (
	"errors"
	"sync"
	"testing"
	"time"
)

type fakeDiagnosisService struct {
	diagnosis       RunDiagnosis
	diagnoseErr     error
	recordErr       error
	markErr         error
	recordedRuns    []Occurrence
	notifiedDays    []string
	isNotifiedAfter bool
}

func (f *fakeDiagnosisService) DiagnoseLastRun() (RunDiagnosis, error) {
	diagnosis := f.diagnosis
	if f.isNotifiedAfter && len(f.notifiedDays) > 0 {
		diagnosis.IsFailureNotified = true
		diagnosis.HasRecord = true
	}
	return diagnosis, f.diagnoseErr
}

func (f *fakeDiagnosisService) RecordNotEvaluatedRun(occurrence Occurrence) error {
	f.recordedRuns = append(f.recordedRuns, occurrence)
	return f.recordErr
}

func (f *fakeDiagnosisService) MarkFailureNotified(occurrenceDay string) error {
	f.notifiedDays = append(f.notifiedDays, occurrenceDay)
	return f.markErr
}

func failedDiagnosis(outcome string, hasRecord bool, isNotified bool) RunDiagnosis {
	occurrence := Occurrence{Day: "2026-12-18", ScheduledAt: time.Date(2026, 12, 18, 3, 0, 0, 0, time.UTC)}
	return RunDiagnosis{Verdict: RunVerdict{Outcome: outcome, Occurrence: &occurrence}, HasRecord: hasRecord, IsFailureNotified: isNotified}
}

func newTestDiagnoser(service *fakeDiagnosisService) (*Diagnoser, *[]string) {
	messages := []string{}
	diagnoser := NewDiagnoser(service, func(message string) { messages = append(messages, message) }, time.Minute)
	return diagnoser, &messages
}

func TestDiagnoserRecordsNotEvaluatedNotifiesAndMarksWhenThereIsNoRow(t *testing.T) {
	service := &fakeDiagnosisService{diagnosis: failedDiagnosis(outcomeNotEvaluated, false, false)}
	diagnoser, messages := newTestDiagnoser(service)

	diagnoser.diagnose()

	if len(service.recordedRuns) != 1 || service.recordedRuns[0].Day != "2026-12-18" {
		t.Fatalf("expected the not_evaluated row to be inserted, got %+v", service.recordedRuns)
	}
	if len(*messages) != 1 || len(service.notifiedDays) != 1 || service.notifiedDays[0] != "2026-12-18" {
		t.Fatalf("expected one notification and one mark, got %v %v", *messages, service.notifiedDays)
	}
}

func TestDiagnoserNotifiesOnlyOncePerOccurrence(t *testing.T) {
	service := &fakeDiagnosisService{diagnosis: failedDiagnosis(outcomeNotEvaluated, false, false), isNotifiedAfter: true}
	diagnoser, messages := newTestDiagnoser(service)

	diagnoser.diagnose()
	diagnoser.diagnose()
	diagnoser.diagnose()

	if len(*messages) != 1 || len(service.recordedRuns) != 1 {
		t.Fatalf("expected a single notification and insert, got messages=%d inserts=%d", len(*messages), len(service.recordedRuns))
	}
}

func TestDiagnoserNotifiesEachFailureOutcomeWithoutInsertingWhenARowExists(t *testing.T) {
	for _, outcome := range []string{outcomeCommandFailed, outcomeNotShutDown, outcomeNotEvaluated} {
		t.Run(outcome, func(t *testing.T) {
			service := &fakeDiagnosisService{diagnosis: failedDiagnosis(outcome, true, false)}
			diagnoser, messages := newTestDiagnoser(service)

			diagnoser.diagnose()

			if len(*messages) != 1 || len(service.recordedRuns) != 0 || len(service.notifiedDays) != 1 {
				t.Fatalf("unexpected effects messages=%v inserts=%v marks=%v", *messages, service.recordedRuns, service.notifiedDays)
			}
		})
	}
}

func TestDiagnoserIgnoresNonFailureOutcomes(t *testing.T) {
	for _, outcome := range []string{outcomeShutDown, outcomeCancelled, outcomePostponed, outcomeServerOffline, outcomeNone} {
		t.Run(outcome, func(t *testing.T) {
			service := &fakeDiagnosisService{diagnosis: failedDiagnosis(outcome, true, false)}
			diagnoser, messages := newTestDiagnoser(service)

			diagnoser.diagnose()

			if len(*messages) != 0 || len(service.notifiedDays) != 0 {
				t.Fatalf("unexpected notification for %s", outcome)
			}
		})
	}
}

func TestDiagnoserDoesNotNotifyWhenDiagnosisFails(t *testing.T) {
	service := &fakeDiagnosisService{diagnoseErr: errors.New("db down")}
	diagnoser, messages := newTestDiagnoser(service)

	diagnoser.diagnose()

	if len(*messages) != 0 {
		t.Fatalf("unexpected notification: %v", *messages)
	}
}

func TestDiagnoserDoesNotNotifyWhenInsertingTheRowFails(t *testing.T) {
	service := &fakeDiagnosisService{diagnosis: failedDiagnosis(outcomeNotEvaluated, false, false), recordErr: errors.New("db down")}
	diagnoser, messages := newTestDiagnoser(service)

	diagnoser.diagnose()

	if len(*messages) != 0 || len(service.notifiedDays) != 0 {
		t.Fatalf("expected no notification, got %v %v", *messages, service.notifiedDays)
	}
}

func TestDiagnoserSurvivesFailureToMarkNotified(t *testing.T) {
	service := &fakeDiagnosisService{diagnosis: failedDiagnosis(outcomeCommandFailed, true, false), markErr: errors.New("db down")}
	diagnoser, messages := newTestDiagnoser(service)

	diagnoser.diagnose()

	if len(*messages) != 1 {
		t.Fatalf("expected the notification, got %v", *messages)
	}
}

func TestDiagnoserIgnoresFailureWithoutOccurrence(t *testing.T) {
	service := &fakeDiagnosisService{diagnosis: RunDiagnosis{Verdict: RunVerdict{Outcome: outcomeNotEvaluated}}}
	diagnoser, messages := newTestDiagnoser(service)

	diagnoser.diagnose()

	if len(*messages) != 0 {
		t.Fatalf("unexpected notification: %v", *messages)
	}
}

func TestDiagnoserRunsOnStartAndOnEachInterval(t *testing.T) {
	service := &countingDiagnosisService{}
	diagnoser := NewDiagnoser(service, func(string) {}, 10*time.Millisecond)

	diagnoser.Start()
	deadline := time.Now().Add(2 * time.Second)
	for service.callCount() < 3 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	diagnoser.Stop()

	if service.callCount() < 3 {
		t.Fatalf("expected an initial run and ticks, got %d calls", service.callCount())
	}
}

func TestNewDiagnoserDefaultsTheInterval(t *testing.T) {
	if diagnoser := NewDiagnoser(&fakeDiagnosisService{}, nil, 0); diagnoser.interval != DefaultDiagnoseInterval {
		t.Fatalf("expected the default interval, got %v", diagnoser.interval)
	}
}

type countingDiagnosisService struct {
	fakeDiagnosisService
	mutex sync.Mutex
	calls int
}

func (c *countingDiagnosisService) DiagnoseLastRun() (RunDiagnosis, error) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.calls++
	return RunDiagnosis{Verdict: RunVerdict{Outcome: outcomeNone}}, nil
}

func (c *countingDiagnosisService) callCount() int {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	return c.calls
}
