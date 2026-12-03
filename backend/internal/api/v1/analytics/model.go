package analytics

import (
	"database/sql"
	"time"
)

type PeriodConfig struct {
	Label    string
	Interval string
}

type StorageKpisModel struct {
	UsedBytes    int64
	GrowthBytes  int64
	FilesAdded   int64
	FilesTotal   int64
	FoldersTotal int64
}

type StorageTiersModel struct {
	HotBytes  int64
	ColdBytes int64
}

type StorageTimeSeriesModel struct {
	Date      time.Time
	UsedBytes int64
}

type TypeDistributionModel struct {
	Category string
	Count    int64
	Bytes    int64
}

type ExtensionDistributionModel struct {
	Extension string
	Count     int64
	Bytes     int64
}

type FolderHotModel struct {
	ParentPath string
	NewFiles   int64
	AddedBytes int64
	LastEvent  sql.NullTime
}

type FolderUsageModel struct {
	ParentPath   string
	TotalFiles   int64
	TotalBytes   int64
	LastModified sql.NullTime
}

type RecentFileModel struct {
	ID         int
	Name       string
	Path       string
	ParentPath string
	Size       int64
	Format     string
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type DuplicatesSummaryModel struct {
	GroupsTotal      int64
	FilesTotal       int64
	ReclaimableBytes int64
}

type DuplicateGroupModel struct {
	Signature       string
	Copies          int64
	ItemSize        int64
	ReclaimableSize int64
	Paths           []string
}

type DuplicateCopyModel struct {
	ID        int       `json:"id"`
	Path      string    `json:"path"`
	UpdatedAt time.Time `json:"updated_at"`
	Tier      string    `json:"tier"`
}

type DuplicateGroupDetailModel struct {
	DuplicateGroupModel
	Files []DuplicateCopyModel
}

type LibraryMediaTypeModel struct {
	MediaType    string
	Total        int64
	WithMetadata int64
	Pending      int64
	Failed       int64
}

type LibrarySummaryModel struct {
	CategorizedMedia  int64
	AudioWithMetadata int64
	VideoWithMetadata int64
	ImageWithMetadata int64
	ImageClassified   int64
	ByMediaType       []LibraryMediaTypeModel
}

type ProcessingSummaryModel struct {
	MetadataPending   int64
	MetadataFailed    int64
	ThumbnailPending  int64
	ThumbnailFailed   int64
	RecurringTimeouts int64
}

type LogErrorModel struct {
	Name        string
	Description sql.NullString
	CreatedAt   time.Time
}

type HealthModel struct {
	Status        sql.NullString
	LastScanStart sql.NullTime
	LastScanEnd   sql.NullTime
	IndexedFiles  int64
	ErrorsLast24h int64
	RecentErrors  []LogErrorModel
}

type AIUsageGroupModel struct {
	Name string
	AIUsageModel
}

type AIUsageModel struct {
	Total        uint64
	Success      uint64
	Failure      uint64
	TotalTokens  uint64
	AvgLatencyMs int64
}
