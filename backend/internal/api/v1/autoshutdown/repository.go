package autoshutdown

import (
	"database/sql"
	"errors"
	"fmt"

	"nas-go/api/pkg/database"
	queries "nas-go/api/pkg/database/queries/autoshutdown"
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
		scanErr := tx.QueryRow(queries.GetSettingsQuery).Scan(&document)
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
		_, execErr := tx.Exec(queries.UpsertSettingsQuery, document)
		return execErr
	})
	if err != nil {
		return fmt.Errorf("UpsertSettingsDocument: %w", err)
	}
	return nil
}

func (r *Repository) GetLastFiredDay() (string, bool, error) {
	var day string
	isFound := true

	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		scanErr := tx.QueryRow(queries.GetLastFiredDayQuery).Scan(&day)
		if errors.Is(scanErr, sql.ErrNoRows) {
			isFound = false
			return nil
		}
		return scanErr
	})
	if err != nil {
		return "", false, fmt.Errorf("GetLastFiredDay: %w", err)
	}
	return day, isFound, nil
}

func (r *Repository) UpsertLastFiredDay(day string) error {
	err := r.DbContext.ExecTx(func(tx *sql.Tx) error {
		_, execErr := tx.Exec(queries.UpsertLastFiredDayQuery, day)
		return execErr
	})
	if err != nil {
		return fmt.Errorf("UpsertLastFiredDay: %w", err)
	}
	return nil
}

func (r *Repository) GetShutdownTimeMedian() (float64, int, error) {
	var medianSeconds sql.NullFloat64
	var sampleSize int

	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		return tx.QueryRow(queries.GetShutdownTimeMedianQuery).Scan(&medianSeconds, &sampleSize)
	})
	if err != nil {
		return 0, 0, fmt.Errorf("GetShutdownTimeMedian: %w", err)
	}

	if !medianSeconds.Valid {
		return 0, sampleSize, nil
	}
	return medianSeconds.Float64, sampleSize, nil
}

func (r *Repository) GetRunningJobType() (string, bool, error) {
	var jobType string
	isFound := true

	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		scanErr := tx.QueryRow(queries.GetRunningJobTypeQuery).Scan(&jobType)
		if errors.Is(scanErr, sql.ErrNoRows) {
			isFound = false
			return nil
		}
		return scanErr
	})
	if err != nil {
		return "", false, fmt.Errorf("GetRunningJobType: %w", err)
	}
	return jobType, isFound, nil
}

// HasActiveVideoPlayback reports whether any client synced a playing,
// uncompleted video within the last 2 minutes, measured on the database clock.
func (r *Repository) HasActiveVideoPlayback() (bool, error) {
	var isPlaying bool
	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		return tx.QueryRow(queries.HasActiveVideoPlaybackQuery).Scan(&isPlaying)
	})
	if err != nil {
		return false, fmt.Errorf("HasActiveVideoPlayback: %w", err)
	}
	return isPlaying, nil
}

// HasActiveMusicPlayback reports whether any client synced a playing music
// player state within the last 2 minutes, measured on the database clock.
func (r *Repository) HasActiveMusicPlayback() (bool, error) {
	var isPlaying bool
	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		return tx.QueryRow(queries.HasActiveMusicPlaybackQuery).Scan(&isPlaying)
	})
	if err != nil {
		return false, fmt.Errorf("HasActiveMusicPlayback: %w", err)
	}
	return isPlaying, nil
}
