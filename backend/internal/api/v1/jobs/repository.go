package jobs

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/lib/pq"

	"nas-go/api/pkg/database"
	queries "nas-go/api/pkg/database/queries/jobs"
	"nas-go/api/pkg/utils"
)

type Repository struct {
	DbContext *database.DbContext
}

func NewRepository(database *database.DbContext) *Repository {
	return &Repository{database}
}

func (r *Repository) GetDbContext() *database.DbContext {
	return r.DbContext
}

// nullableJSON maps an empty/nil byte slice to a SQL NULL instead of letting
// lib/pq encode it as the empty string "", which a JSON column rejects with
// "invalid input syntax for type json". Steps without a payload (e.g.
// ai_playlist_cluster) rely on this to persist payload/depends_on as NULL.
func nullableJSON(raw []byte) any {
	if len(raw) == 0 {
		return nil
	}
	return raw
}

func (r *Repository) CreateJob(tx *sql.Tx, job JobModel) (JobModel, error) {
	var startedAt sql.NullTime
	var endedAt sql.NullTime

	err := tx.QueryRow(
		queries.InsertJobQuery,
		job.Type,
		job.Priority,
		job.Scope,
		job.Status,
		job.CancelRequested,
		job.LastError,
	).Scan(
		&job.ID,
		&job.Type,
		&job.Priority,
		&job.Scope,
		&job.Status,
		&job.CreatedAt,
		&startedAt,
		&endedAt,
		&job.CancelRequested,
		&job.LastError,
	)
	if err != nil {
		return job, fmt.Errorf("CreateJob: %w", err)
	}

	if startedAt.Valid {
		value := startedAt.Time
		job.StartedAt = &value
	}
	if endedAt.Valid {
		value := endedAt.Time
		job.EndedAt = &value
	}

	return job, nil
}

// HasPendingJobForPath reports whether a queued/running job already exists for
// the given file path, used to skip creating duplicate processing jobs.
func (r *Repository) HasPendingJobForPath(path string) (bool, error) {
	var exists bool
	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		return tx.QueryRow(queries.HasPendingJobForPathQuery, path).Scan(&exists)
	})
	if err != nil {
		return false, fmt.Errorf("HasPendingJobForPath: %w", err)
	}
	return exists, nil
}

// FindPendingReindexJobID returns the id of the queued/running reindex job
// registered under reindexKey, and whether one exists.
func (r *Repository) FindPendingReindexJobID(reindexKey string) (int, bool, error) {
	var pendingJobID int
	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		return tx.QueryRow(queries.FindPendingReindexJobQuery, reindexKey).Scan(&pendingJobID)
	})
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, fmt.Errorf("FindPendingReindexJobID: %w", err)
	}
	return pendingJobID, true, nil
}

// FindPendingJobIDByTypeAndScope returns the id of the queued/running job of
// jobType whose scope equals scope, and whether one exists.
func (r *Repository) FindPendingJobIDByTypeAndScope(jobType string, scope []byte) (int, bool, error) {
	var pendingJobID int
	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		return tx.QueryRow(queries.FindPendingJobByTypeAndScopeQuery, jobType, nullableJSON(scope)).Scan(&pendingJobID)
	})
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, fmt.Errorf("FindPendingJobIDByTypeAndScope: %w", err)
	}
	return pendingJobID, true, nil
}

func (r *Repository) CreateStep(tx *sql.Tx, step StepModel) (StepModel, error) {
	var startedAt sql.NullTime
	var endedAt sql.NullTime

	err := tx.QueryRow(
		queries.InsertStepQuery,
		step.JobID,
		step.Type,
		step.Status,
		nullableJSON(step.DependsOn),
		step.Attempts,
		step.MaxAttempts,
		step.LastError,
		step.Progress,
		nullableJSON(step.Payload),
	).Scan(
		&step.ID,
		&step.JobID,
		&step.Type,
		&step.Status,
		&step.DependsOn,
		&step.Attempts,
		&step.MaxAttempts,
		&step.LastError,
		&step.Progress,
		&step.Payload,
		&step.CreatedAt,
		&startedAt,
		&endedAt,
	)
	if err != nil {
		return step, fmt.Errorf("CreateStep: %w", err)
	}

	if startedAt.Valid {
		value := startedAt.Time
		step.StartedAt = &value
	}
	if endedAt.Valid {
		value := endedAt.Time
		step.EndedAt = &value
	}

	return step, nil
}

func (r *Repository) GetJobByID(id int) (JobModel, error) {
	var job JobModel
	var startedAt sql.NullTime
	var endedAt sql.NullTime

	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		return tx.QueryRow(queries.GetJobByIDQuery, id).Scan(
			&job.ID,
			&job.Type,
			&job.Priority,
			&job.Scope,
			&job.Status,
			&job.CreatedAt,
			&startedAt,
			&endedAt,
			&job.CancelRequested,
			&job.LastError,
		)
	})
	if err != nil {
		return job, fmt.Errorf("GetJobByID: %w", err)
	}

	if startedAt.Valid {
		value := startedAt.Time
		job.StartedAt = &value
	}
	if endedAt.Valid {
		value := endedAt.Time
		job.EndedAt = &value
	}

	return job, nil
}

func (r *Repository) ListJobs(filter JobFilter, page int, pageSize int) (utils.PaginationResponse[JobModel], error) {
	response := utils.PaginationResponse[JobModel]{
		Items: []JobModel{},
		Pagination: utils.Pagination{
			Page:     page,
			PageSize: pageSize,
		},
	}

	args := []any{
		!filter.Status.HasValue,
		filter.Status.Value,
		!filter.Type.HasValue,
		filter.Type.Value,
		!filter.Priority.HasValue,
		filter.Priority.Value,
		pageSize + 1,
		utils.CalculateOffset(page, pageSize),
		!filter.IsChronological,
		filter.IsAscending,
	}

	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		rows, queryErr := tx.Query(queries.ListJobsQuery, args...)
		if queryErr != nil {
			return queryErr
		}
		defer rows.Close()

		for rows.Next() {
			var job JobModel
			var startedAt sql.NullTime
			var endedAt sql.NullTime

			if scanErr := rows.Scan(
				&job.ID,
				&job.Type,
				&job.Priority,
				&job.Scope,
				&job.Status,
				&job.CreatedAt,
				&startedAt,
				&endedAt,
				&job.CancelRequested,
				&job.LastError,
			); scanErr != nil {
				return scanErr
			}

			if startedAt.Valid {
				value := startedAt.Time
				job.StartedAt = &value
			}
			if endedAt.Valid {
				value := endedAt.Time
				job.EndedAt = &value
			}

			response.Items = append(response.Items, job)
		}

		return nil
	})
	if err != nil {
		return response, fmt.Errorf("ListJobs: %w", err)
	}

	response.UpdatePagination()
	return response, nil
}

func (r *Repository) GetStepsByJobID(jobID int) ([]StepModel, error) {
	response := []StepModel{}

	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		rows, queryErr := tx.Query(queries.GetStepsByJobIDQuery, jobID)
		if queryErr != nil {
			return queryErr
		}
		defer rows.Close()

		for rows.Next() {
			step, scanErr := scanStep(rows)
			if scanErr != nil {
				return scanErr
			}
			response = append(response, step)
		}

		return nil
	})
	if err != nil {
		return response, fmt.Errorf("GetStepsByJobID: %w", err)
	}

	return response, nil
}

func (r *Repository) GetStepsByJobIDs(jobIDs []int) (map[int][]StepModel, error) {
	stepsByJobID := map[int][]StepModel{}
	if len(jobIDs) == 0 {
		return stepsByJobID, nil
	}

	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		rows, queryErr := tx.Query(queries.ListStepsByJobIDsQuery, pq.Array(jobIDs))
		if queryErr != nil {
			return queryErr
		}
		defer rows.Close()

		for rows.Next() {
			step, scanErr := scanStep(rows)
			if scanErr != nil {
				return scanErr
			}
			stepsByJobID[step.JobID] = append(stepsByJobID[step.JobID], step)
		}

		return nil
	})
	if err != nil {
		return map[int][]StepModel{}, fmt.Errorf("GetStepsByJobIDs: %w", err)
	}

	return stepsByJobID, nil
}

func scanStep(rows *sql.Rows) (StepModel, error) {
	var step StepModel
	var startedAt sql.NullTime
	var endedAt sql.NullTime

	if scanErr := rows.Scan(
		&step.ID,
		&step.JobID,
		&step.Type,
		&step.Status,
		&step.DependsOn,
		&step.Attempts,
		&step.MaxAttempts,
		&step.LastError,
		&step.Progress,
		&step.Payload,
		&step.CreatedAt,
		&startedAt,
		&endedAt,
	); scanErr != nil {
		return StepModel{}, scanErr
	}

	if startedAt.Valid {
		value := startedAt.Time
		step.StartedAt = &value
	}
	if endedAt.Valid {
		value := endedAt.Time
		step.EndedAt = &value
	}

	return step, nil
}

func (r *Repository) UpdateJobExecution(
	tx *sql.Tx,
	jobID int,
	status string,
	startedAt *time.Time,
	endedAt *time.Time,
	cancelRequested *bool,
	lastError *string,
) (bool, error) {
	result, err := tx.Exec(
		queries.UpdateJobExecutionQuery,
		status,
		startedAt,
		endedAt,
		cancelRequested,
		lastError,
		jobID,
	)
	if err != nil {
		return false, fmt.Errorf("UpdateJobExecution: %w", err)
	}

	affectedRows, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("UpdateJobExecution rows affected: %w", err)
	}

	if affectedRows > 1 {
		return false, fmt.Errorf("UpdateJobExecution affected more than one row")
	}

	return affectedRows == 1, nil
}

func (r *Repository) CancelActiveJob(jobID int) (bool, error) {
	var canceledJobID int
	err := r.DbContext.ExecTx(func(tx *sql.Tx) error {
		return tx.QueryRow(queries.CancelJobQuery, jobID).Scan(&canceledJobID)
	})
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("CancelActiveJob: %w", err)
	}
	return true, nil
}

func (r *Repository) UpdateStepExecution(
	tx *sql.Tx,
	stepID int,
	status string,
	progress int,
	attempts int,
	startedAt *time.Time,
	endedAt *time.Time,
	lastError *string,
) (bool, error) {
	result, err := tx.Exec(
		queries.UpdateStepExecutionQuery,
		status,
		progress,
		attempts,
		startedAt,
		endedAt,
		lastError,
		stepID,
	)
	if err != nil {
		return false, fmt.Errorf("UpdateStepExecution: %w", err)
	}

	affectedRows, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("UpdateStepExecution rows affected: %w", err)
	}

	if affectedRows > 1 {
		return false, fmt.Errorf("UpdateStepExecution affected more than one row")
	}

	return affectedRows == 1, nil
}

// ClaimJob atomically moves a job from expectedStatus to running. It returns
// false when the job is no longer in expectedStatus, meaning another execution
// already took it.
func (r *Repository) ClaimJob(tx *sql.Tx, jobID int, expectedStatus string, startedAt time.Time) (bool, error) {
	return r.claimRow("ClaimJob", tx, queries.ClaimJobQuery, jobID, expectedStatus, startedAt)
}

// ClaimStep atomically moves a step from expectedStatus to running and records
// the attempt number. It returns false when the step is no longer in
// expectedStatus.
func (r *Repository) ClaimStep(tx *sql.Tx, stepID int, expectedStatus string, attempts int, startedAt time.Time) (bool, error) {
	return r.claimRow("ClaimStep", tx, queries.ClaimStepQuery, stepID, expectedStatus, attempts, startedAt)
}

func (r *Repository) claimRow(operation string, tx *sql.Tx, query string, args ...any) (bool, error) {
	execution, err := tx.Exec(query, args...)
	if err != nil {
		return false, fmt.Errorf("%s: %w", operation, err)
	}

	affectedRows, err := execution.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("%s rows affected: %w", operation, err)
	}

	return affectedRows == 1, nil
}

// DeferStepForTimeout returns a step to the queue after a timeout without
// consuming its retry budget (attempts is reset to the pre-run value) and bumps
// timeout_count, which is the signal tracked for files stuck in recurring
// timeouts.
func (r *Repository) DeferStepForTimeout(tx *sql.Tx, stepID int, attempts int, lastError string) (bool, error) {
	result, err := tx.Exec(queries.DeferStepTimeoutQuery, stepID, attempts, lastError)
	if err != nil {
		return false, fmt.Errorf("DeferStepForTimeout: %w", err)
	}

	affectedRows, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("DeferStepForTimeout rows affected: %w", err)
	}

	return affectedRows == 1, nil
}

// RecoverInterruptedWork resets jobs and steps stranded in 'running' (e.g. the
// process stopped mid-execution) back to 'queued' so the scheduler reprocesses
// them. Returns the number of jobs and steps reset. Run once on startup, before
// the scheduler begins polling.
func (r *Repository) RecoverInterruptedWork(tx *sql.Tx) (int64, int64, error) {
	stepResult, err := tx.Exec(queries.RecoverInterruptedStepsQuery)
	if err != nil {
		return 0, 0, fmt.Errorf("RecoverInterruptedWork steps: %w", err)
	}
	stepsReset, err := stepResult.RowsAffected()
	if err != nil {
		return 0, 0, fmt.Errorf("RecoverInterruptedWork steps affected: %w", err)
	}

	jobResult, err := tx.Exec(queries.RecoverInterruptedJobsQuery)
	if err != nil {
		return 0, 0, fmt.Errorf("RecoverInterruptedWork jobs: %w", err)
	}
	jobsReset, err := jobResult.RowsAffected()
	if err != nil {
		return 0, 0, fmt.Errorf("RecoverInterruptedWork jobs affected: %w", err)
	}

	return jobsReset, stepsReset, nil
}

// RequeueJob sends a job back to the tail of the queue by marking it queued and
// setting next_attempt_at to now, so FIFO ordering picks it up after everything
// already waiting.
func (r *Repository) RequeueJob(tx *sql.Tx, jobID int) (bool, error) {
	result, err := tx.Exec(queries.RequeueJobQuery, jobID)
	if err != nil {
		return false, fmt.Errorf("RequeueJob: %w", err)
	}

	affectedRows, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("RequeueJob rows affected: %w", err)
	}

	return affectedRows == 1, nil
}

// DeleteExpiredFinishedJobs removes jobs in a terminal status whose end (or
// creation, when never ended) is older than the retention window. Their steps
// go with them through ON DELETE CASCADE. Returns the number of jobs deleted.
func (r *Repository) DeleteExpiredFinishedJobs() (int64, error) {
	var deletedJobs int64
	err := r.GetDbContext().ExecTx(func(tx *sql.Tx) error {
		result, execErr := tx.Exec(queries.DeleteExpiredFinishedJobsQuery)
		if execErr != nil {
			return execErr
		}
		rows, rowsErr := result.RowsAffected()
		if rowsErr != nil {
			return rowsErr
		}
		deletedJobs = rows
		return nil
	})
	if err != nil {
		return 0, fmt.Errorf("DeleteExpiredFinishedJobs: %w", err)
	}
	return deletedJobs, nil
}

// GetTakeoutImportIDsByJobIDs returns the takeout import id of each job that has one, keyed by job id, in one query.
func (r *Repository) GetTakeoutImportIDsByJobIDs(jobIDs []int) (map[int]int, error) {
	return r.entityIDsByJobIDs(queries.ListTakeoutImportIDsByJobIDsQuery, jobIDs)
}

// GetIngestDownloadIDsByJobIDs returns the ingest download id of each job that has one, keyed by job id, in one query.
func (r *Repository) GetIngestDownloadIDsByJobIDs(jobIDs []int) (map[int]int, error) {
	return r.entityIDsByJobIDs(queries.ListIngestDownloadIDsByJobIDsQuery, jobIDs)
}

func (r *Repository) entityIDsByJobIDs(query string, jobIDs []int) (map[int]int, error) {
	entityIDsByJobID := map[int]int{}
	if len(jobIDs) == 0 {
		return entityIDsByJobID, nil
	}

	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		rows, queryErr := tx.Query(query, pq.Array(jobIDs))
		if queryErr != nil {
			return queryErr
		}
		defer rows.Close()

		for rows.Next() {
			var jobID, entityID int
			if scanErr := rows.Scan(&jobID, &entityID); scanErr != nil {
				return scanErr
			}
			entityIDsByJobID[jobID] = entityID
		}
		return rows.Err()
	})
	if err != nil {
		return map[int]int{}, fmt.Errorf("entityIDsByJobIDs: %w", err)
	}
	return entityIDsByJobID, nil
}

// CountActiveJobs counts the jobs still waiting or running in one query.
func (r *Repository) CountActiveJobs() (ActiveJobsCountModel, error) {
	var activeJobsCount ActiveJobsCountModel
	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		return tx.QueryRow(queries.CountActiveJobsQuery).Scan(&activeJobsCount.Queued, &activeJobsCount.Running)
	})
	if err != nil {
		return ActiveJobsCountModel{}, fmt.Errorf("CountActiveJobs: %w", err)
	}
	return activeJobsCount, nil
}
