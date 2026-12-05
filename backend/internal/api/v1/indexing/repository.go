package indexing

import (
	"database/sql"
	"fmt"

	"github.com/lib/pq"

	"nas-go/api/internal/api/v1/documenttext"
	"nas-go/api/pkg/database"
	queries "nas-go/api/pkg/database/queries/indexing"
)

type Repository struct {
	DbContext *database.DbContext
}

func NewRepository(dbContext *database.DbContext) *Repository {
	return &Repository{DbContext: dbContext}
}

// GetFullScanState returns the oldest queued or running full scan job and the
// most recently finished one, in a single query.
func (repository *Repository) GetFullScanState() (FullScanState, error) {
	var state FullScanState
	err := repository.DbContext.QueryTx(func(tx *sql.Tx) error {
		var activeJobID sql.NullInt64
		var lastFinishedAt sql.NullTime
		var lastFinishedStatus sql.NullString
		if err := tx.QueryRow(queries.FullScanStateQuery).Scan(&activeJobID, &lastFinishedAt, &lastFinishedStatus); err != nil {
			return err
		}
		if activeJobID.Valid {
			jobID := int(activeJobID.Int64)
			state.ActiveJobID = &jobID
		}
		if lastFinishedAt.Valid {
			finishedAt := lastFinishedAt.Time
			state.LastFinishedAt = &finishedAt
		}
		if lastFinishedStatus.Valid {
			status := lastFinishedStatus.String
			state.LastFinishedStatus = &status
		}
		return nil
	})
	if err != nil {
		return FullScanState{}, fmt.Errorf("indexing: get full scan state: %w", err)
	}
	return state, nil
}

// CountPendingStages returns how many checksum, metadata and thumbnail steps
// are queued or running, and how many documents still need text indexing.
func (repository *Repository) CountPendingStages() (PendingStagesDto, error) {
	var pendingStages PendingStagesDto
	err := repository.DbContext.QueryTx(func(tx *sql.Tx) error {
		return tx.QueryRow(queries.PendingStageCountsQuery, pq.Array(documenttext.IndexableFormats())).Scan(
			&pendingStages.Checksum,
			&pendingStages.Metadata,
			&pendingStages.Thumbnail,
			&pendingStages.DocumentText,
		)
	})
	if err != nil {
		return PendingStagesDto{}, fmt.Errorf("indexing: count pending stages: %w", err)
	}
	return pendingStages, nil
}
