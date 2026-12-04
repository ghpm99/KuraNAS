package tiering

import (
	"time"

	"nas-go/api/internal/settingrange"
)

// SettingsDto is both the response of GET /tiering/settings and the body of
// PUT /tiering/settings.
type SettingsDto struct {
	Enabled       bool   `json:"enabled"`
	ColdDirPath   string `json:"cold_dir_path"`
	MinAgeDays    int    `json:"min_age_days"`
	MinSizeBytes  int64  `json:"min_size_bytes"`
	IntervalHours int    `json:"interval_hours"`
}

// StatusDto reports the latest migration run (GET /tiering/status).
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

// TierUsageDto reports the hot/cold split (GET /tiering/usage), one small
// payload per concern per the endpoint-granularity rule.
type TierUsageDto struct {
	HotFiles  int   `json:"hot_files"`
	HotBytes  int64 `json:"hot_bytes"`
	ColdFiles int   `json:"cold_files"`
	ColdBytes int64 `json:"cold_bytes"`
}

func (m SettingsModel) toDto() SettingsDto {
	return SettingsDto{
		Enabled:       m.Enabled,
		ColdDirPath:   m.ColdDirPath,
		MinAgeDays:    m.MinAgeDays,
		MinSizeBytes:  m.MinSizeBytes,
		IntervalHours: m.IntervalHours,
	}
}

func (d SettingsDto) toModel() SettingsModel {
	return SettingsModel{
		Enabled:       d.Enabled,
		ColdDirPath:   d.ColdDirPath,
		MinAgeDays:    d.MinAgeDays,
		MinSizeBytes:  d.MinSizeBytes,
		IntervalHours: d.IntervalHours,
	}
}

func (d SettingsDto) checkRanges() error {
	return settingrange.FirstViolation(
		settingrange.Bounds{Field: "min_age_days", Value: int64(d.MinAgeDays), Minimum: 1, Maximum: maxMinAgeDays},
		settingrange.Bounds{Field: "min_size_bytes", Value: d.MinSizeBytes, Minimum: 1, Maximum: maxMinSizeBytes},
		settingrange.Bounds{Field: "interval_hours", Value: int64(d.IntervalHours), Minimum: 1, Maximum: maxIntervalHours},
	)
}

func (m TierCountsModel) toDto() TierUsageDto {
	return TierUsageDto{
		HotFiles:  m.HotFiles,
		HotBytes:  m.HotBytes,
		ColdFiles: m.ColdFiles,
		ColdBytes: m.ColdBytes,
	}
}

// FileLocationDto is the response of POST /tiering/promote/:file_id: where the
// file's bytes live after the promotion.
type FileLocationDto struct {
	FileID   int    `json:"file_id"`
	Tier     string `json:"tier"`
	DiskPath string `json:"disk_path"`
}
