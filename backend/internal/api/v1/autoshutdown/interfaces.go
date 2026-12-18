package autoshutdown

import (
	"time"

	"nas-go/api/pkg/database"
)

type RepositoryInterface interface {
	GetDbContext() *database.DbContext
	GetSettingsDocument() (string, bool, error)
	UpsertSettingsDocument(document string) error
	// GetLastFiredDay returns the day ("2006-01-02") of the last shutdown
	// warning opened by the scheduler, with found false when none was recorded.
	GetLastFiredDay() (day string, found bool, err error)
	// UpsertLastFiredDay records the day of the last shutdown warning opened.
	UpsertLastFiredDay(day string) error
	// GetShutdownTimeMedian returns the median time-of-day (seconds since
	// midnight) of recorded MACHINE_SHUTDOWN events (host power-offs, not process restarts) and how many samples backed it.
	GetShutdownTimeMedian() (medianSeconds float64, sampleSize int, err error)
	// GetRunningJobType returns the type of a running backup or tier migration
	// worker job, with found false when none is running.
	GetRunningJobType() (jobType string, found bool, err error)
	// HasActiveVideoPlayback reports whether a client synced a playing video
	// within the last 2 minutes.
	HasActiveVideoPlayback() (isPlaying bool, err error)
	// HasActiveMusicPlayback reports whether a client synced a playing music
	// player state within the last 2 minutes.
	HasActiveMusicPlayback() (isPlaying bool, err error)
	// UpsertRun records the outcome of an occurrence, replacing an earlier
	// outcome of the same day and keeping its failure notification mark.
	UpsertRun(record RunRecord) error
	// InsertRunIfAbsent records the outcome only when the day has no row yet.
	InsertRunIfAbsent(record RunRecord) error
	GetRun(day string) (record RunRecord, found bool, err error)
	// GetLastConcludedRun returns the row with the latest scheduled_at not
	// after scheduledNotAfter.
	GetLastConcludedRun(scheduledNotAfter time.Time) (record RunRecord, found bool, err error)
	MarkRunFailureNotified(day string, notifiedAt time.Time) error
}

type ServiceInterface interface {
	GetSettings() (SettingsDto, error)
	UpdateSettings(dto SettingsDto) (SettingsDto, error)
	SuggestedTime() (SuggestedTimeDto, error)
	// LastRun returns the diagnosed result of the most recent concluded
	// occurrence.
	LastRun() (LastRunDto, error)
	SchedulerInterface
	RunRecorder
	DiagnosisInterface
}

// DiagnosisInterface is what the background diagnoser consumes.
type DiagnosisInterface interface {
	DiagnoseLastRun() (RunDiagnosis, error)
	RecordNotEvaluatedRun(occurrence Occurrence) error
	MarkFailureNotified(occurrenceDay string) error
}

// SchedulerInterface is the narrow capability the background scheduler consumes:
// it asks, on each tick, whether a shutdown is due at the given instant.
type SchedulerInterface interface {
	// DueNow reports whether the configured shutdown should fire now: the
	// feature is enabled and now falls within dueWindow after the scheduled
	// time of today's or yesterday's occurrence. When due, Day identifies that
	// occurrence and GraceSeconds is the warning period to apply.
	DueNow(now time.Time) (DueShutdown, error)
	// LastFiredDay returns the day of the last occurrence that opened a
	// warning, or an empty string when none was recorded.
	LastFiredDay() (day string, err error)
	// RecordFiredDay persists the day of the occurrence that opened a warning.
	RecordFiredDay(day string) error
	// IsEnabled reports whether the automatic shutdown is currently enabled.
	IsEnabled() (isEnabled bool, err error)
}

// CountdownInterface is what the handlers need from the shutdown warning state.
type CountdownInterface interface {
	Status() StatusDto
	CancelToday() (StatusDto, error)
}
