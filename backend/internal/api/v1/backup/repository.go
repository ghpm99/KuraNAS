package backup

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	backupengine "nas-go/api/internal/worker/backup"
	"nas-go/api/pkg/database"
	queries "nas-go/api/pkg/database/queries/backup"

	"github.com/lib/pq"
)

type Repository struct {
	DbContext *database.DbContext
}

func NewRepository(db *database.DbContext) *Repository {
	return &Repository{DbContext: db}
}

func (r *Repository) GetDbContext() *database.DbContext {
	return r.DbContext
}

func (r *Repository) GetSettingsDocument() (string, bool, error) {
	var document string
	found := true

	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		scanErr := tx.QueryRow(queries.GetBackupSettingsQuery).Scan(&document)
		if errors.Is(scanErr, sql.ErrNoRows) {
			found = false
			return nil
		}
		return scanErr
	})

	if err != nil {
		return "", false, fmt.Errorf("GetSettingsDocument: %w", err)
	}
	return document, found, nil
}

func (r *Repository) UpsertSettingsDocument(document string) error {
	err := r.DbContext.ExecTx(func(tx *sql.Tx) error {
		_, execErr := tx.Exec(queries.UpsertBackupSettingsQuery, document)
		return execErr
	})
	if err != nil {
		return fmt.Errorf("UpsertSettingsDocument: %w", err)
	}
	return nil
}

func (r *Repository) CountPendingFiles(rootPaths []string) (int, error) {
	var pending int

	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		return tx.QueryRow(queries.CountPendingBackupQuery, pq.Array(rootPaths)).Scan(&pending)
	})

	if err != nil {
		return 0, fmt.Errorf("CountPendingFiles: %w", err)
	}
	return pending, nil
}

func (r *Repository) GetLastRun() (LastRunModel, bool, error) {
	var run LastRunModel
	found := true

	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		var startedAt, endedAt sql.NullTime
		scanErr := tx.QueryRow(queries.GetLastBackupJobQuery).Scan(
			&run.JobID, &run.Status, &run.CreatedAt, &startedAt, &endedAt, &run.LastError,
		)
		if errors.Is(scanErr, sql.ErrNoRows) {
			found = false
			return nil
		}
		if scanErr != nil {
			return scanErr
		}
		if startedAt.Valid {
			run.StartedAt = &startedAt.Time
		}
		if endedAt.Valid {
			run.EndedAt = &endedAt.Time
		}
		return nil
	})

	if err != nil {
		return LastRunModel{}, false, fmt.Errorf("GetLastRun: %w", err)
	}
	return run, found, nil
}

func (r *Repository) StampLastBackup(path string, at time.Time) error {
	err := r.DbContext.ExecTx(func(tx *sql.Tx) error {
		_, execErr := tx.Exec(queries.UpdateLastBackupByPathQuery, path, at)
		return execErr
	})
	if err != nil {
		return fmt.Errorf("StampLastBackup: %w", err)
	}
	return nil
}

func (r *Repository) ListColdFiles() ([]backupengine.ColdFile, error) {
	var coldFiles []backupengine.ColdFile

	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		rows, queryErr := tx.Query(queries.ListColdFilesQuery)
		if queryErr != nil {
			return queryErr
		}
		defer rows.Close()

		for rows.Next() {
			var coldFile backupengine.ColdFile
			if scanErr := rows.Scan(&coldFile.LogicalPath, &coldFile.PhysicalPath); scanErr != nil {
				return scanErr
			}
			coldFiles = append(coldFiles, coldFile)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, fmt.Errorf("ListColdFiles: %w", err)
	}
	return coldFiles, nil
}
