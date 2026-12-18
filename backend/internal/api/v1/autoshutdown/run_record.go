package autoshutdown

import "time"

const (
	recordedPostponed      = "postponed"
	recordedCancelled      = "cancelled"
	recordedShutdownIssued = "shutdown_issued"
	recordedCommandFailed  = "command_failed"
	recordedNotEvaluated   = "not_evaluated"
)

// Occurrence identifies one scheduled run: the calendar day it belongs to
// ("2006-01-02") and the instant the shutdown was scheduled for.
type Occurrence struct {
	Day         string
	ScheduledAt time.Time
}

// RunRecord is the last outcome recorded for an occurrence. FailureNotifiedAt
// is set once the failure notification for that occurrence was delivered.
type RunRecord struct {
	Occurrence        Occurrence
	Outcome           string
	ReasonKey         string
	IssuedAt          *time.Time
	FailureNotifiedAt *time.Time
}

// RunRecorder persists the outcome of an occurrence; a later outcome for the
// same occurrence replaces the earlier one.
type RunRecorder interface {
	RecordRun(record RunRecord) error
}
