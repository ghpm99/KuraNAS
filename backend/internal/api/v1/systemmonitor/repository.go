package systemmonitor

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"nas-go/api/pkg/database"
	queries "nas-go/api/pkg/database/queries/systemmonitor"
	"nas-go/api/pkg/utils"
)

type Repository struct {
	dbContext *database.DbContext
}

func NewRepository(dbContext *database.DbContext) *Repository {
	return &Repository{dbContext: dbContext}
}

func (r *Repository) SaveIncident(incident Incident, evidence []Evidence) error {
	err := r.dbContext.ExecTx(func(tx *sql.Tx) error {
		var incidentID int
		if err := tx.QueryRow(queries.UpsertIncidentQuery,
			incident.key(), incident.Kind, incident.Severity(), incident.Component, incident.StartedAt,
			incident.EndedAt, incident.OccurrenceCount, incident.PeakDuration.Milliseconds(),
		).Scan(&incidentID); err != nil {
			return err
		}
		for _, item := range evidence {
			if _, err := tx.Exec(queries.InsertEvidenceQuery, incidentID, item.ObservedAt, item.Source, item.Description, item.RawText); err != nil {
				return err
			}
		}
		return nil
	})
	return wrapFailure("SaveIncident", err)
}

func (r *Repository) AttachEvidenceNearby(evidence Evidence, tolerance time.Duration) error {
	return r.exec("AttachEvidenceNearby", queries.AttachEvidenceToNearbyIncidentsQuery,
		evidence.ObservedAt, evidence.Source, evidence.Description, evidence.RawText, tolerance.Seconds())
}

func (r *Repository) HasIncidentNear(kind IncidentKind, instant time.Time, tolerance time.Duration) (bool, error) {
	var hasIncident bool
	err := r.dbContext.QueryTx(func(tx *sql.Tx) error {
		return tx.QueryRow(queries.HasIncidentNearQuery, kind, instant, tolerance.Seconds()).Scan(&hasIncident)
	})
	return hasIncident, wrapFailure("HasIncidentNear", err)
}

func (r *Repository) ListIncidents(filter IncidentFilter, page int, pageSize int) (utils.PaginationResponse[Incident], error) {
	incidents := utils.PaginationResponse[Incident]{
		Items:      []Incident{},
		Pagination: utils.Pagination{Page: page, PageSize: pageSize},
	}
	err := r.queryRows(queries.ListIncidentsQuery, func(rows *sql.Rows) error {
		incident, scanErr := scanIncident(rows)
		incidents.Items = append(incidents.Items, incident)
		return scanErr
	}, filter.Kind, filter.Severity, filter.StartedFrom, filter.StartedBefore, pageSize+1, utils.CalculateOffset(page, pageSize))
	if err != nil {
		return utils.PaginationResponse[Incident]{}, wrapFailure("ListIncidents", err)
	}
	incidents.UpdatePagination()
	return incidents, nil
}

func (r *Repository) GetIncident(id int) (Incident, error) {
	var incident Incident
	err := r.dbContext.QueryTx(func(tx *sql.Tx) error {
		var scanErr error
		incident, scanErr = scanIncident(tx.QueryRow(queries.GetIncidentQuery, id))
		return scanErr
	})
	if errors.Is(err, sql.ErrNoRows) {
		return Incident{}, ErrIncidentNotFound
	}
	return incident, wrapFailure("GetIncident", err)
}

func (r *Repository) ListEvidence(incidentID int) ([]Evidence, error) {
	evidence := []Evidence{}
	err := r.queryRows(queries.ListEvidenceQuery, func(rows *sql.Rows) error {
		var item Evidence
		scanErr := rows.Scan(&item.ObservedAt, &item.Source, &item.Description, &item.RawText)
		evidence = append(evidence, item)
		return scanErr
	}, incidentID)
	return evidence, wrapFailure("ListEvidence", err)
}

func (r *Repository) SummarizeIncidents(startedFrom *time.Time, startedBefore *time.Time) ([]KindSummary, error) {
	summaries := []KindSummary{}
	err := r.queryRows(queries.SummarizeIncidentsQuery, func(rows *sql.Rows) error {
		var summary KindSummary
		var totalMilliseconds int64
		scanErr := rows.Scan(&summary.Kind, &summary.IncidentCount, &totalMilliseconds)
		summary.TotalDuration = time.Duration(totalMilliseconds) * time.Millisecond
		summaries = append(summaries, summary)
		return scanErr
	}, startedFrom, startedBefore)
	return summaries, wrapFailure("SummarizeIncidents", err)
}

func (r *Repository) ListKindActivity() ([]KindActivity, error) {
	activities := []KindActivity{}
	err := r.queryRows(queries.ListLatestIncidentByKindQuery, func(rows *sql.Rows) error {
		var activity KindActivity
		scanErr := rows.Scan(&activity.Kind, &activity.IsOngoing, &activity.LastStartedAt)
		activities = append(activities, activity)
		return scanErr
	})
	return activities, wrapFailure("ListKindActivity", err)
}

func (r *Repository) CloseOpenIncidents(endedAt time.Time) error {
	return r.exec("CloseOpenIncidents", queries.CloseOpenIncidentsQuery, endedAt)
}

func (r *Repository) GetState() (RunState, bool, error) {
	var state RunState
	err := r.dbContext.QueryTx(func(tx *sql.Tx) error {
		return tx.QueryRow(queries.GetStateQuery).Scan(
			&state.MonitoringSince, &state.LastAliveAt, &state.IsStoppedCleanly, &state.LastEventRecordID)
	})
	if errors.Is(err, sql.ErrNoRows) {
		return RunState{}, false, nil
	}
	return state, err == nil, wrapFailure("GetState", err)
}

func (r *Repository) MarkRunning(aliveAt time.Time) error {
	return r.exec("MarkRunning", queries.MarkRunningQuery, aliveAt)
}

func (r *Repository) MarkStopped(stoppedAt time.Time) error {
	return r.exec("MarkStopped", queries.MarkStoppedQuery, stoppedAt)
}

func (r *Repository) UpdateLastEventRecordID(recordID int64) error {
	return r.exec("UpdateLastEventRecordID", queries.UpdateLastEventRecordIDQuery, recordID)
}

func (r *Repository) exec(operation string, query string, arguments ...any) error {
	err := r.dbContext.ExecTx(func(tx *sql.Tx) error {
		_, execErr := tx.Exec(query, arguments...)
		return execErr
	})
	return wrapFailure(operation, err)
}

func (r *Repository) queryRows(query string, scanRow func(rows *sql.Rows) error, arguments ...any) error {
	return r.dbContext.QueryTx(func(tx *sql.Tx) error {
		rows, err := tx.Query(query, arguments...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			if err := scanRow(rows); err != nil {
				return err
			}
		}
		return rows.Err()
	})
}

type rowScanner interface {
	Scan(destinations ...any) error
}

func scanIncident(row rowScanner) (Incident, error) {
	var incident Incident
	var severity Severity
	var endedAt sql.NullTime
	var peakMilliseconds int64
	err := row.Scan(&incident.ID, &incident.Kind, &severity, &incident.Component,
		&incident.StartedAt, &endedAt, &incident.OccurrenceCount, &peakMilliseconds)
	if endedAt.Valid {
		incident.EndedAt = &endedAt.Time
	}
	incident.PeakDuration = time.Duration(peakMilliseconds) * time.Millisecond
	return incident, err
}

func wrapFailure(operation string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("systemmonitor %s: %w", operation, err)
}
