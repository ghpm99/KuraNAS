package files

import (
	"database/sql"
	"fmt"

	queries "nas-go/api/pkg/database/queries/files"

	"github.com/lib/pq"
)

// GetPathsByFileIDs returns the absolute path of every non-deleted file in
// fileIDs, keyed by id, in a single query. Missing or deleted ids are absent.
func (r *Repository) GetPathsByFileIDs(fileIDs []int) (map[int]string, error) {
	pathsByFileID := make(map[int]string, len(fileIDs))
	if len(fileIDs) == 0 {
		return pathsByFileID, nil
	}

	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		rows, err := tx.Query(queries.GetPathsByFileIDsQuery, pq.Array(fileIDs))
		if err != nil {
			return err
		}
		defer rows.Close()

		for rows.Next() {
			var fileID int
			var path string
			if scanErr := rows.Scan(&fileID, &path); scanErr != nil {
				return scanErr
			}
			pathsByFileID[fileID] = path
		}
		return rows.Err()
	})
	if err != nil {
		return nil, fmt.Errorf("GetPathsByFileIDs: %w", err)
	}
	return pathsByFileID, nil
}
