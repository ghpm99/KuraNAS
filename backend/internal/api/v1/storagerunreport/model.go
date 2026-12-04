package storagerunreport

import (
	"time"

	"nas-go/api/internal/worker/runfailure"
)

const (
	RunKindBackup  = "backup"
	RunKindTiering = "tiering"
)

const (
	OutcomeCompleted             = "completed"
	OutcomeCompletedWithFailures = "completed_with_failures"
	OutcomeFailed                = "failed"
)

// ReportModel is the persisted outcome of one backup or tiering run, keyed by
// the worker job that executed it.
type ReportModel struct {
	JobID       int
	RunKind     string
	Outcome     string
	StartedAt   time.Time
	EndedAt     time.Time
	Copied      int
	Versioned   int
	Purged      int
	Demoted     int
	Promoted    int
	Failures    int
	FailedItems []runfailure.FailedItem
}

// OutcomeFor classifies a finished run: failed when it aborted with an error,
// completed_with_failures when it finished but skipped some items.
func OutcomeFor(didAbort bool, failures int) string {
	if didAbort {
		return OutcomeFailed
	}
	if failures > 0 {
		return OutcomeCompletedWithFailures
	}
	return OutcomeCompleted
}
