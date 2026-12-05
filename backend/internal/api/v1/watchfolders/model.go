package watchfolders

import "time"

type WatchFolderModel struct {
	ID            int
	Path          string
	Label         string
	Enabled       bool
	LastScanAt    *time.Time
	ImportedCount int64
	CreatedAt     time.Time
	UpdatedAt     time.Time
}
