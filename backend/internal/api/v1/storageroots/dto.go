package storageroots

import "time"

type StorageRootDto struct {
	ID        int       `json:"id"`
	Path      string    `json:"path"`
	Label     string    `json:"label"`
	Enabled   bool      `json:"enabled"`
	CreatedAt time.Time `json:"created_at"`
	// IndexingJobID is the job indexing the root, only on the response of a
	// create or re-enable that started one.
	IndexingJobID *int `json:"indexing_job_id,omitempty"`
}

type CreateStorageRootDto struct {
	Path    string `json:"path"`
	Label   string `json:"label"`
	Enabled *bool  `json:"enabled"`
}

// UpdateStorageRootDto changes label/enabled; the path is immutable (delete
// and re-add to move a root).
type UpdateStorageRootDto struct {
	Label   string `json:"label"`
	Enabled *bool  `json:"enabled"`
}

type StorageRootSituation string

const (
	StorageRootSituationActive      StorageRootSituation = "active"
	StorageRootSituationDisabled    StorageRootSituation = "disabled"
	StorageRootSituationUnavailable StorageRootSituation = "unavailable"
)

type StorageRootSituationDto struct {
	Situation StorageRootSituation `json:"situation"`
}

type StorageRootIndexedItemsDto struct {
	Files   int64 `json:"files"`
	Folders int64 `json:"folders"`
}

type StorageRootVolumeSpaceDto struct {
	TotalBytes     int64 `json:"total_bytes"`
	AvailableBytes int64 `json:"available_bytes"`
	UsedBytes      int64 `json:"used_bytes"`
}
