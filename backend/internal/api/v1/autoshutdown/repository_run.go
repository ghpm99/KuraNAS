package autoshutdown

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	queries "nas-go/api/pkg/database/queries/autoshutdown"
)

func (r *Repository) UpsertRun(record RunRecord) error {
	err := r.DbContext.ExecTx(func(tx *sql.Tx) error {
		_, execErr := tx.Exec(queries.UpsertRunQuery, runInsertArguments(record)...)
		return execErr
	})
	if err != nil {
		return fmt.Errorf("UpsertRun: %w", err)
	}
	return nil
}

func (r *Repository) InsertRunIfAbsent(record RunRecord) error {
	err := r.DbContext.ExecTx(func(tx *sql.Tx) error {
		_, execErr := tx.Exec(queries.InsertRunIfAbsentQuery, runInsertArguments(record)...)
		return execErr
	})
	if err != nil {
		return fmt.Errorf("InsertRunIfAbsent: %w", err)
	}
	return nil
}

func (r *Repository) GetRun(day string) (RunRecord, bool, error) {
	return r.queryRun("GetRun", queries.GetRunQuery, day)
}

func (r *Repository) GetLastConcludedRun(scheduledNotAfter time.Time) (RunRecord, bool, error) {
	return r.queryRun("GetLastConcludedRun", queries.GetLastConcludedRunQuery, scheduledNotAfter)
}

func (r *Repository) MarkRunFailureNotified(day string, notifiedAt time.Time) error {
	err := r.DbContext.ExecTx(func(tx *sql.Tx) error {
		_, execErr := tx.Exec(queries.MarkRunFailureNotifiedQuery, day, notifiedAt)
		return execErr
	})
	if err != nil {
		return fmt.Errorf("MarkRunFailureNotified: %w", err)
	}
	return nil
}

func runInsertArguments(record RunRecord) []any {
	return []any{record.Occurrence.Day, record.Occurrence.ScheduledAt, record.Outcome, record.ReasonKey, record.IssuedAt}
}

func (r *Repository) queryRun(operation string, query string, argument any) (RunRecord, bool, error) {
	var record RunRecord
	var issuedAt, failureNotifiedAt sql.NullTime
	isFound := true

	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		scanErr := tx.QueryRow(query, argument).Scan(
			&record.Occurrence.Day, &record.Occurrence.ScheduledAt, &record.Outcome,
			&record.ReasonKey, &issuedAt, &failureNotifiedAt)
		if errors.Is(scanErr, sql.ErrNoRows) {
			isFound = false
			return nil
		}
		return scanErr
	})
	if err != nil {
		return RunRecord{}, false, fmt.Errorf("%s: %w", operation, err)
	}
	record.IssuedAt = nullTimeToPointer(issuedAt)
	record.FailureNotifiedAt = nullTimeToPointer(failureNotifiedAt)
	return record, isFound, nil
}

func nullTimeToPointer(nullTime sql.NullTime) *time.Time {
	if !nullTime.Valid {
		return nil
	}
	return &nullTime.Time
}
