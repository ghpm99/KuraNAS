package indexing

import "time"

const (
	ScopeAll    = "all"
	ScopeRoot   = "root"
	ScopeFolder = "folder"
)

type ReindexRequestDto struct {
	Scope    string `json:"scope"`
	RootID   int    `json:"root_id"`
	FolderID int    `json:"folder_id"`
}

type ReindexJobDto struct {
	JobID int `json:"job_id"`
}

type ReindexConflictDto struct {
	Error string `json:"error"`
	JobID int    `json:"job_id"`
}

const (
	ScanStateUpToDate = "up_to_date"
	ScanStateIndexing = "indexing"
	ScanStateError    = "error"
)

type ScanStatusDto struct {
	State              string     `json:"state"`
	ActiveJobID        *int       `json:"active_job_id"`
	LastFullScanAt     *time.Time `json:"last_full_scan_at"`
	LastFullScanStatus *string    `json:"last_full_scan_status"`
	NextScanAt         *time.Time `json:"next_scan_at"`
	ScanIntervalHours  int        `json:"scan_interval_hours"`
}

type PendingStagesDto struct {
	Checksum     int64 `json:"checksum"`
	Metadata     int64 `json:"metadata"`
	Thumbnail    int64 `json:"thumbnail"`
	DocumentText int64 `json:"document_text"`
}

type FullScanState struct {
	ActiveJobID        *int
	LastFinishedAt     *time.Time
	LastFinishedStatus *string
}
