package storagerunreport

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"nas-go/api/internal/worker/runfailure"
	"nas-go/api/pkg/database"
	queries "nas-go/api/pkg/database/queries/storagerunreport"
)

type Repository struct {
	DbContext *database.DbContext
}

func NewRepository(db *database.DbContext) *Repository {
	return &Repository{DbContext: db}
}

func (r *Repository) Insert(report ReportModel) error {
	failedItems := report.FailedItems
	if failedItems == nil {
		failedItems = []runfailure.FailedItem{}
	}
	encodedFailedItems, err := json.Marshal(failedItems)
	if err != nil {
		return fmt.Errorf("Insert: %w", err)
	}

	err = r.DbContext.ExecTx(func(tx *sql.Tx) error {
		_, execErr := tx.Exec(
			queries.InsertStorageRunReportQuery,
			report.JobID, report.RunKind, report.Outcome, report.StartedAt, report.EndedAt,
			report.Copied, report.Versioned, report.Purged, report.Demoted, report.Promoted,
			report.Failures, string(encodedFailedItems),
		)
		return execErr
	})
	if err != nil {
		return fmt.Errorf("Insert: %w", err)
	}
	return nil
}

func (r *Repository) GetLastByKind(runKind string) (ReportModel, bool, error) {
	var report ReportModel
	isFound := true

	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		var encodedFailedItems []byte
		scanErr := tx.QueryRow(queries.GetLastStorageRunReportQuery, runKind).Scan(
			&report.JobID, &report.RunKind, &report.Outcome, &report.StartedAt, &report.EndedAt,
			&report.Copied, &report.Versioned, &report.Purged, &report.Demoted, &report.Promoted,
			&report.Failures, &encodedFailedItems,
		)
		if errors.Is(scanErr, sql.ErrNoRows) {
			isFound = false
			return nil
		}
		if scanErr != nil {
			return scanErr
		}
		return json.Unmarshal(encodedFailedItems, &report.FailedItems)
	})
	if err != nil {
		return ReportModel{}, false, fmt.Errorf("GetLastByKind: %w", err)
	}
	return report, isFound, nil
}
