package autoshutdown

import (
	"strings"
	"time"

	"nas-go/api/pkg/i18n"
)

const (
	outcomeShutDown      = "shut_down"
	outcomeCancelled     = "cancelled"
	outcomePostponed     = "postponed"
	outcomeCommandFailed = "command_failed"
	outcomeNotShutDown   = "not_shut_down"
	outcomeNotEvaluated  = "not_evaluated"
	outcomeServerOffline = "server_offline"
	outcomeNone          = "none"

	concludedAfter = 30 * time.Minute
)

// RunVerdict is the diagnosed result of one occurrence. Occurrence is nil only
// for the "none" outcome; ReasonKey is filled only for "postponed".
type RunVerdict struct {
	Outcome    string
	Occurrence *Occurrence
	ReasonKey  string
}

// IsFailure reports whether the outcome is one of the three failures that
// notify the owner.
func (v RunVerdict) IsFailure() bool {
	switch v.Outcome {
	case outcomeCommandFailed, outcomeNotShutDown, outcomeNotEvaluated:
		return true
	}
	return false
}

// Message returns the translated text of the outcome; for "postponed" it
// includes the translated reason.
func (v RunVerdict) Message() string {
	if v.Outcome == outcomePostponed {
		return i18n.Translate("AUTO_SHUTDOWN_RUN_POSTPONED", i18n.GetMessage(v.ReasonKey))
	}
	return i18n.GetMessage("AUTO_SHUTDOWN_RUN_" + strings.ToUpper(v.Outcome))
}

type verdictInput struct {
	IsEnabled         bool
	ScheduledClock    time.Time
	ScheduleChangedAt *time.Time
	Now               time.Time
	ProcessStartedAt  time.Time
	OccurrenceRun     *RunRecord
	LastRun           *RunRecord
}

func mostRecentConcludedOccurrence(scheduledClock time.Time, now time.Time) Occurrence {
	todayAt := scheduledAtOn(scheduledClock, now)
	if !todayAt.Add(concludedAfter).After(now) {
		return occurrenceAt(todayAt)
	}
	return occurrenceAt(scheduledAtOn(scheduledClock, now.AddDate(0, 0, -1)))
}

func occurrenceAt(scheduledAt time.Time) Occurrence {
	return Occurrence{Day: scheduledAt.Format(dayLayout), ScheduledAt: scheduledAt}
}

func computeVerdict(input verdictInput) RunVerdict {
	occurrence := mostRecentConcludedOccurrence(input.ScheduledClock, input.Now)
	if !input.IsEnabled || isBeforeScheduleChange(occurrence, input.ScheduleChangedAt) {
		return verdictFromLastRun(input.LastRun, input.ProcessStartedAt)
	}
	if input.OccurrenceRun != nil {
		return verdictFromRecord(*input.OccurrenceRun, input.ProcessStartedAt)
	}
	return verdictWithoutRecord(occurrence, input.ProcessStartedAt)
}

func isBeforeScheduleChange(occurrence Occurrence, scheduleChangedAt *time.Time) bool {
	return scheduleChangedAt != nil && occurrence.ScheduledAt.Before(*scheduleChangedAt)
}

func verdictFromLastRun(lastRun *RunRecord, processStartedAt time.Time) RunVerdict {
	if lastRun == nil {
		return RunVerdict{Outcome: outcomeNone}
	}
	return verdictFromRecord(*lastRun, processStartedAt)
}

func verdictWithoutRecord(occurrence Occurrence, processStartedAt time.Time) RunVerdict {
	if processStartedAt.Before(occurrence.ScheduledAt.Add(dueWindow)) {
		return RunVerdict{Outcome: outcomeNotEvaluated, Occurrence: &occurrence}
	}
	return RunVerdict{Outcome: outcomeServerOffline, Occurrence: &occurrence}
}

func verdictFromRecord(record RunRecord, processStartedAt time.Time) RunVerdict {
	occurrence := record.Occurrence
	verdict := RunVerdict{Occurrence: &occurrence}
	switch record.Outcome {
	case recordedPostponed:
		verdict.Outcome = outcomePostponed
		verdict.ReasonKey = record.ReasonKey
	case recordedCancelled:
		verdict.Outcome = outcomeCancelled
	case recordedCommandFailed:
		verdict.Outcome = outcomeCommandFailed
	case recordedNotEvaluated:
		verdict.Outcome = outcomeNotEvaluated
	default:
		verdict.Outcome = outcomeAfterShutdownIssued(record.IssuedAt, processStartedAt)
	}
	return verdict
}

func outcomeAfterShutdownIssued(issuedAt *time.Time, processStartedAt time.Time) string {
	if issuedAt != nil && processStartedAt.After(*issuedAt) {
		return outcomeShutDown
	}
	return outcomeNotShutDown
}
