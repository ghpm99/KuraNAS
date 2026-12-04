package backup

import (
	"database/sql"
	"errors"

	"nas-go/api/internal/api/v1/jobs"
	"nas-go/api/internal/worker/job"
	"nas-go/api/pkg/database"
)

// ErrBackupDisabled flags a run request while backup is off or has no destination.
var ErrBackupDisabled = errors.New("backup: disabled or not configured")

// ErrBackupInProgress flags a run request while a backup_run job is queued or running.
var ErrBackupInProgress = errors.New("backup: a run is already queued or running")

// JobEnqueuer is the slice of the jobs repository needed to queue a backup_run.
type JobEnqueuer interface {
	GetDbContext() *database.DbContext
	CreateJob(tx *sql.Tx, job jobs.JobModel) (jobs.JobModel, error)
	CreateStep(tx *sql.Tx, step jobs.StepModel) (jobs.StepModel, error)
}

// SetJobEnqueuer sets where RunNow queues the backup_run job.
func (s *Service) SetJobEnqueuer(enqueuer JobEnqueuer) {
	s.jobEnqueuer = enqueuer
}

// RunNow queues a backup_run job outside the schedule and returns its id.
// It fails with ErrBackupDisabled when the feature is off or unconfigured and
// with ErrBackupInProgress when a run is already queued or running.
func (s *Service) RunNow() (int, error) {
	settings, err := s.loadSettings()
	if err != nil {
		return 0, err
	}
	if !settings.Enabled || settings.DestinationPath == "" {
		return 0, ErrBackupDisabled
	}
	isRunInFlight, err := s.isRunInFlight()
	if err != nil {
		return 0, err
	}
	if isRunInFlight {
		return 0, ErrBackupInProgress
	}
	if s.jobEnqueuer == nil {
		return 0, errors.New("backup: job enqueuer not configured")
	}
	return s.enqueueBackupRun()
}

func (s *Service) isRunInFlight() (bool, error) {
	lastRun, isFound, err := s.repository.GetLastRun()
	if err != nil {
		return false, err
	}
	return isFound && isInFlightStatus(lastRun.Status), nil
}

func isInFlightStatus(status string) bool {
	return status == string(job.JobStatusQueued) || status == string(job.JobStatusRunning)
}

func (s *Service) enqueueBackupRun() (int, error) {
	var queuedJobID int
	err := database.ExecOptionalTx(s.jobEnqueuer.GetDbContext(), func(tx *sql.Tx) error {
		queuedJob, createErr := s.jobEnqueuer.CreateJob(tx, jobs.JobModel{
			Type:     string(job.JobTypeBackupRun),
			Priority: string(job.JobPriorityNormal),
			Scope:    []byte("{}"),
			Status:   string(job.JobStatusQueued),
		})
		if createErr != nil {
			return createErr
		}
		_, stepErr := s.jobEnqueuer.CreateStep(tx, jobs.StepModel{
			JobID:       queuedJob.ID,
			Type:        string(job.StepTypeBackupRun),
			Status:      string(job.StepStatusQueued),
			DependsOn:   []byte("[]"),
			MaxAttempts: 1,
			Payload:     []byte("{}"),
		})
		if stepErr != nil {
			return stepErr
		}
		queuedJobID = queuedJob.ID
		return nil
	})
	return queuedJobID, err
}
