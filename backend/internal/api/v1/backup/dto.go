package backup

import (
	"time"

	"nas-go/api/internal/settingrange"
)

// SettingsDto is both the response of GET /backup/settings and the body of
// PUT /backup/settings.
type SettingsDto struct {
	Enabled         bool   `json:"enabled"`
	DestinationPath string `json:"destination_path"`
	RetentionDays   int    `json:"retention_days"`
	IntervalHours   int    `json:"interval_hours"`
}

// StatusDto reports the latest backup run (GET /backup/status).
type StatusDto struct {
	Enabled   bool       `json:"enabled"`
	HasRun    bool       `json:"has_run"`
	Status    string     `json:"status"`
	JobID     *int       `json:"job_id"`
	StartedAt *time.Time `json:"started_at"`
	EndedAt   *time.Time `json:"ended_at"`
	LastError string     `json:"last_error"`
	NextRunAt *time.Time `json:"next_run_at"`
}

// PendingDto counts files not yet (or no longer) covered by a backup
// (GET /backup/pending).
type PendingDto struct {
	PendingFiles int `json:"pending_files"`
}

func (m SettingsModel) toDto() SettingsDto {
	return SettingsDto{
		Enabled:         m.Enabled,
		DestinationPath: m.DestinationPath,
		RetentionDays:   m.RetentionDays,
		IntervalHours:   m.IntervalHours,
	}
}

func (d SettingsDto) toModel() SettingsModel {
	return SettingsModel{
		Enabled:         d.Enabled,
		DestinationPath: d.DestinationPath,
		RetentionDays:   d.RetentionDays,
		IntervalHours:   d.IntervalHours,
	}
}

func (d SettingsDto) checkRanges() error {
	return settingrange.FirstViolation(
		settingrange.Bounds{Field: "retention_days", Value: int64(d.RetentionDays), Minimum: 1, Maximum: maxRetentionDays},
		settingrange.Bounds{Field: "interval_hours", Value: int64(d.IntervalHours), Minimum: 1, Maximum: maxIntervalHours},
	)
}
