package files

import (
	"database/sql"
	"fmt"
	"path/filepath"

	queries "nas-go/api/pkg/database/queries/files"

	"github.com/lib/pq"
)

func (r *Repository) GetDownloadSelectionSummary(fileIds []int) (DownloadSelectionSummary, error) {
	var summary DownloadSelectionSummary

	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		row := tx.QueryRow(
			queries.GetDownloadSelectionSummaryQuery,
			pq.Array(fileIds), File, Directory, string(filepath.Separator),
		)
		return row.Scan(&summary.FoundItemCount, &summary.FileCount, &summary.TotalSizeBytes)
	})
	if err != nil {
		return DownloadSelectionSummary{}, fmt.Errorf("GetDownloadSelectionSummary: %w", err)
	}
	return summary, nil
}
