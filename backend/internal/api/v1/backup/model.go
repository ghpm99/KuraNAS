package backup

import (
	"encoding/json"
	"time"
)

const (
	defaultRetentionDays = 30
	defaultIntervalHours = 24
	maxRetentionDays     = 3650
	maxIntervalHours     = 720
)

// SettingsModel is the persisted backup configuration (one JSON document under
// the backup_settings key in app_settings).
type SettingsModel struct {
	Enabled         bool   `json:"enabled"`
	DestinationPath string `json:"destination_path"`
	RetentionDays   int    `json:"retention_days"`
	IntervalHours   int    `json:"interval_hours"`
}

// withDefaults backfills zero values so documents persisted before a field
// existed (or hand-edited ones) resolve to safe behavior.
func (m SettingsModel) withDefaults() SettingsModel {
	if m.RetentionDays <= 0 {
		m.RetentionDays = defaultRetentionDays
	}
	if m.IntervalHours <= 0 {
		m.IntervalHours = defaultIntervalHours
	}
	return m
}

func defaultSettings() SettingsModel {
	return SettingsModel{}.withDefaults()
}

func decodeSettings(document string) (SettingsModel, error) {
	var settings SettingsModel
	if err := json.Unmarshal([]byte(document), &settings); err != nil {
		return SettingsModel{}, err
	}
	return settings.withDefaults(), nil
}

func encodeSettings(settings SettingsModel) (string, error) {
	payload, err := json.Marshal(settings)
	if err != nil {
		return "", err
	}
	return string(payload), nil
}

// NextRunAt is when the scheduler will start the next backup_run: nil while
// the feature is off or unconfigured, now when no run ever happened, otherwise
// the end (or creation, for a run that never ended) of the last run plus the
// configured interval.
func (m SettingsModel) NextRunAt(lastRun *LastRunModel, now time.Time) *time.Time {
	if !m.Enabled || m.DestinationPath == "" {
		return nil
	}
	if lastRun == nil {
		return &now
	}
	referenceTime := lastRun.CreatedAt
	if lastRun.EndedAt != nil {
		referenceTime = *lastRun.EndedAt
	}
	nextRunAt := referenceTime.Add(time.Duration(m.IntervalHours) * time.Hour)
	return &nextRunAt
}

// LastRunModel mirrors the latest backup_run row in worker_job.
type LastRunModel struct {
	JobID     int
	Status    string
	CreatedAt time.Time
	StartedAt *time.Time
	EndedAt   *time.Time
	LastError string
}
