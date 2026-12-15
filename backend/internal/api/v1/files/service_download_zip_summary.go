package files

import (
	"database/sql"
	"fmt"
)

func (s *Service) GetDownloadZipSummary(fileIds []int) (DownloadZipSummaryDto, error) {
	summary, err := s.Repository.GetDownloadSelectionSummary(fileIds)
	if err != nil {
		return DownloadZipSummaryDto{}, fmt.Errorf("error fetching download zip summary: %w", err)
	}
	if summary.FoundItemCount < len(fileIds) {
		return DownloadZipSummaryDto{}, sql.ErrNoRows
	}
	return DownloadZipSummaryDto{FileCount: summary.FileCount, TotalSizeBytes: summary.TotalSizeBytes}, nil
}
