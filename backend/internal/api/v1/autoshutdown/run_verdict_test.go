package autoshutdown

import (
	"testing"
	"time"
)

var (
	verdictClock      = time.Date(0, 1, 1, 3, 0, 0, 0, time.UTC)
	verdictScheduled  = time.Date(2026, 12, 18, 3, 0, 0, 0, time.UTC)
	verdictNow        = time.Date(2026, 12, 18, 3, 45, 0, 0, time.UTC)
	longAgoProcess    = time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	verdictOccurrence = Occurrence{Day: "2026-12-18", ScheduledAt: verdictScheduled}
)

func baseVerdictInput() verdictInput {
	changedAt := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	return verdictInput{
		IsEnabled:         true,
		ScheduledClock:    verdictClock,
		ScheduleChangedAt: &changedAt,
		Now:               verdictNow,
		ProcessStartedAt:  longAgoProcess,
	}
}

func recordWithOutcome(outcome string) *RunRecord {
	return &RunRecord{Occurrence: verdictOccurrence, Outcome: outcome}
}

func TestComputeVerdictMapsRecordedOutcomes(t *testing.T) {
	cases := []struct {
		name            string
		record          *RunRecord
		expectedOutcome string
		isFailure       bool
	}{
		{"postponed", &RunRecord{Occurrence: verdictOccurrence, Outcome: recordedPostponed, ReasonKey: "AUTO_SHUTDOWN_POSTPONED_BACKUP"}, outcomePostponed, false},
		{"cancelled", recordWithOutcome(recordedCancelled), outcomeCancelled, false},
		{"command failed", recordWithOutcome(recordedCommandFailed), outcomeCommandFailed, true},
		{"not evaluated row", recordWithOutcome(recordedNotEvaluated), outcomeNotEvaluated, true},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			input := baseVerdictInput()
			input.OccurrenceRun = testCase.record

			verdict := computeVerdict(input)

			if verdict.Outcome != testCase.expectedOutcome || verdict.IsFailure() != testCase.isFailure {
				t.Fatalf("expected %s failure=%v, got %+v", testCase.expectedOutcome, testCase.isFailure, verdict)
			}
			if verdict.Occurrence == nil || *verdict.Occurrence != verdictOccurrence {
				t.Fatalf("unexpected occurrence %+v", verdict.Occurrence)
			}
		})
	}
}

func TestComputeVerdictPostponedCarriesReasonKey(t *testing.T) {
	input := baseVerdictInput()
	input.OccurrenceRun = &RunRecord{Occurrence: verdictOccurrence, Outcome: recordedPostponed, ReasonKey: "AUTO_SHUTDOWN_POSTPONED_UPLOAD"}

	verdict := computeVerdict(input)

	if verdict.ReasonKey != "AUTO_SHUTDOWN_POSTPONED_UPLOAD" {
		t.Fatalf("expected the reason key, got %q", verdict.ReasonKey)
	}
}

func TestComputeVerdictShutdownIssuedDependsOnProcessStart(t *testing.T) {
	issuedAt := time.Date(2026, 12, 18, 3, 1, 0, 0, time.UTC)
	cases := []struct {
		name             string
		processStartedAt time.Time
		issuedAt         *time.Time
		expectedOutcome  string
		isFailure        bool
	}{
		{"process restarted after the command", issuedAt.Add(2 * time.Minute), &issuedAt, outcomeShutDown, false},
		{"process older than the command", issuedAt.Add(-time.Hour), &issuedAt, outcomeNotShutDown, true},
		{"process started exactly at the command", issuedAt, &issuedAt, outcomeNotShutDown, true},
		{"missing issued_at is not a shutdown", issuedAt.Add(time.Hour), nil, outcomeNotShutDown, true},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			input := baseVerdictInput()
			input.ProcessStartedAt = testCase.processStartedAt
			input.OccurrenceRun = &RunRecord{Occurrence: verdictOccurrence, Outcome: recordedShutdownIssued, IssuedAt: testCase.issuedAt}

			verdict := computeVerdict(input)

			if verdict.Outcome != testCase.expectedOutcome || verdict.IsFailure() != testCase.isFailure {
				t.Fatalf("expected %s failure=%v, got %+v", testCase.expectedOutcome, testCase.isFailure, verdict)
			}
		})
	}
}

func TestComputeVerdictWithoutRecordUsesProcessStartAgainstDueWindow(t *testing.T) {
	cases := []struct {
		name             string
		processStartedAt time.Time
		expectedOutcome  string
	}{
		{"running since long before", longAgoProcess, outcomeNotEvaluated},
		{"started inside the due window", verdictScheduled.Add(dueWindow - time.Second), outcomeNotEvaluated},
		{"started exactly when the window closed", verdictScheduled.Add(dueWindow), outcomeServerOffline},
		{"started after the window", verdictScheduled.Add(20 * time.Minute), outcomeServerOffline},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			input := baseVerdictInput()
			input.ProcessStartedAt = testCase.processStartedAt

			verdict := computeVerdict(input)

			if verdict.Outcome != testCase.expectedOutcome {
				t.Fatalf("expected %s, got %+v", testCase.expectedOutcome, verdict)
			}
			if verdict.IsFailure() != (testCase.expectedOutcome == outcomeNotEvaluated) {
				t.Fatalf("unexpected failure flag for %+v", verdict)
			}
		})
	}
}

func TestComputeVerdictUsesYesterdayUntilTodayIsConcluded(t *testing.T) {
	input := baseVerdictInput()
	input.Now = verdictScheduled.Add(concludedAfter - time.Second)
	input.ProcessStartedAt = longAgoProcess

	verdict := computeVerdict(input)

	if verdict.Occurrence == nil || verdict.Occurrence.Day != "2026-12-17" {
		t.Fatalf("expected yesterday's occurrence, got %+v", verdict.Occurrence)
	}

	input.Now = verdictScheduled.Add(concludedAfter)
	verdict = computeVerdict(input)
	if verdict.Occurrence == nil || verdict.Occurrence.Day != "2026-12-18" {
		t.Fatalf("expected today's occurrence at exactly 30 minutes, got %+v", verdict.Occurrence)
	}
}

func TestComputeVerdictBeforeScheduleChangeReturnsLastRecordWithoutInference(t *testing.T) {
	changedAt := verdictScheduled.Add(time.Minute)
	lastRun := &RunRecord{Occurrence: Occurrence{Day: "2026-12-10", ScheduledAt: time.Date(2026, 12, 10, 3, 0, 0, 0, time.UTC)}, Outcome: recordedCancelled}
	input := baseVerdictInput()
	input.ScheduleChangedAt = &changedAt
	input.LastRun = lastRun

	verdict := computeVerdict(input)

	if verdict.Outcome != outcomeCancelled || verdict.Occurrence.Day != "2026-12-10" {
		t.Fatalf("expected the last record, got %+v", verdict)
	}
}

func TestComputeVerdictOccurrenceExactlyAtScheduleChangeIsDiagnosed(t *testing.T) {
	input := baseVerdictInput()
	input.ScheduleChangedAt = &verdictScheduled

	verdict := computeVerdict(input)

	if verdict.Outcome != outcomeNotEvaluated {
		t.Fatalf("expected the occurrence to be diagnosed, got %+v", verdict)
	}
}

func TestComputeVerdictBeforeScheduleChangeWithoutAnyRecordIsNone(t *testing.T) {
	changedAt := verdictNow
	input := baseVerdictInput()
	input.ScheduleChangedAt = &changedAt

	verdict := computeVerdict(input)

	if verdict.Outcome != outcomeNone || verdict.Occurrence != nil || verdict.IsFailure() {
		t.Fatalf("expected none, got %+v", verdict)
	}
}

func TestComputeVerdictDisabledReturnsLastRecordMappedThroughProcessStart(t *testing.T) {
	issuedAt := time.Date(2026, 12, 15, 3, 1, 0, 0, time.UTC)
	input := baseVerdictInput()
	input.IsEnabled = false
	input.ProcessStartedAt = issuedAt.Add(time.Hour)
	input.LastRun = &RunRecord{Occurrence: Occurrence{Day: "2026-12-15", ScheduledAt: issuedAt.Add(-time.Minute)}, Outcome: recordedShutdownIssued, IssuedAt: &issuedAt}

	verdict := computeVerdict(input)

	if verdict.Outcome != outcomeShutDown || verdict.Occurrence.Day != "2026-12-15" {
		t.Fatalf("unexpected verdict %+v", verdict)
	}
}

func TestComputeVerdictDisabledWithoutRecordIsNone(t *testing.T) {
	input := baseVerdictInput()
	input.IsEnabled = false

	if verdict := computeVerdict(input); verdict.Outcome != outcomeNone {
		t.Fatalf("expected none, got %+v", verdict)
	}
}

func TestComputeVerdictWithEmptyScheduleChangedAtDiagnosesTheOccurrence(t *testing.T) {
	input := baseVerdictInput()
	input.ScheduleChangedAt = nil

	if verdict := computeVerdict(input); verdict.Outcome != outcomeNotEvaluated {
		t.Fatalf("expected not_evaluated, got %+v", verdict)
	}
}

func TestRunVerdictMessageIsTranslatedPerOutcome(t *testing.T) {
	outcomes := []string{outcomeShutDown, outcomeCancelled, outcomeCommandFailed, outcomeNotShutDown, outcomeNotEvaluated, outcomeServerOffline, outcomeNone}
	for _, outcome := range outcomes {
		if message := (RunVerdict{Outcome: outcome}).Message(); message == "" {
			t.Fatalf("outcome %s has an empty message", outcome)
		}
	}
	postponed := RunVerdict{Outcome: outcomePostponed, ReasonKey: "AUTO_SHUTDOWN_POSTPONED_BACKUP"}
	if message := postponed.Message(); message == "" {
		t.Fatal("postponed message is empty")
	}
}
