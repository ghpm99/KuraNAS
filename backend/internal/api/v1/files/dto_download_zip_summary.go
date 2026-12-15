package files

type DownloadZipSummaryDto struct {
	FileCount      int   `json:"file_count"`
	TotalSizeBytes int64 `json:"total_size_bytes"`
}

type DownloadSelectionSummary struct {
	FoundItemCount int
	FileCount      int
	TotalSizeBytes int64
}
