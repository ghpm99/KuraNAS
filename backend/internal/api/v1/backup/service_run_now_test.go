package backup

import (
	"database/sql"
	"errors"
	"testing"

	"nas-go/api/internal/api/v1/jobs"
	"nas-go/api/pkg/database"
)

type fakeJobEnqueuer struct {
	createdJobs  []jobs.JobModel
	createdSteps []jobs.StepModel
	createErr    error
}

func (enqueuer *fakeJobEnqueuer) GetDbContext() *database.DbContext { return nil }

func (enqueuer *fakeJobEnqueuer) CreateJob(tx *sql.Tx, queuedJob jobs.JobModel) (jobs.JobModel, error) {
	if enqueuer.createErr != nil {
		return jobs.JobModel{}, enqueuer.createErr
	}
	queuedJob.ID = 77
	enqueuer.createdJobs = append(enqueuer.createdJobs, queuedJob)
	return queuedJob, nil
}

func (enqueuer *fakeJobEnqueuer) CreateStep(tx *sql.Tx, step jobs.StepModel) (jobs.StepModel, error) {
	enqueuer.createdSteps = append(enqueuer.createdSteps, step)
	return step, nil
}

func enabledBackupRepo(t *testing.T) *fakeRepo {
	t.Helper()
	document, err := encodeSettings(SettingsModel{Enabled: true, DestinationPath: t.TempDir(), RetentionDays: 30, IntervalHours: 24})
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	return &fakeRepo{document: document, hasDoc: true}
}

func TestRunNowQueuesOneBackupRunJobWithItsStep(t *testing.T) {
	enqueuer := &fakeJobEnqueuer{}
	service := newTestService(enabledBackupRepo(t))
	service.SetJobEnqueuer(enqueuer)

	jobID, err := service.RunNow()

	if err != nil || jobID != 77 {
		t.Fatalf("jobID=%d err=%v", jobID, err)
	}
	if len(enqueuer.createdJobs) != 1 || enqueuer.createdJobs[0].Type != "backup_run" || enqueuer.createdJobs[0].Status != "queued" {
		t.Fatalf("unexpected jobs %+v", enqueuer.createdJobs)
	}
	if len(enqueuer.createdSteps) != 1 || enqueuer.createdSteps[0].JobID != 77 || enqueuer.createdSteps[0].Type != "backup_run" {
		t.Fatalf("unexpected steps %+v", enqueuer.createdSteps)
	}
}

func TestRunNowRefusesWhileDisabledOrAlreadyRunning(t *testing.T) {
	disabledService := newTestService(&fakeRepo{})
	disabledService.SetJobEnqueuer(&fakeJobEnqueuer{})
	if _, err := disabledService.RunNow(); !errors.Is(err, ErrBackupDisabled) {
		t.Fatalf("disabled: expected ErrBackupDisabled, got %v", err)
	}

	for _, inFlightStatus := range []string{"queued", "running"} {
		repo := enabledBackupRepo(t)
		repo.lastRun = LastRunModel{JobID: 5, Status: inFlightStatus}
		repo.hasLastRun = true
		enqueuer := &fakeJobEnqueuer{}
		service := newTestService(repo)
		service.SetJobEnqueuer(enqueuer)
		if _, err := service.RunNow(); !errors.Is(err, ErrBackupInProgress) {
			t.Fatalf("%s: expected ErrBackupInProgress, got %v", inFlightStatus, err)
		}
		if len(enqueuer.createdJobs) != 0 {
			t.Fatalf("%s: no job may be queued", inFlightStatus)
		}
	}
}

func TestRunNowSurfacesEnqueueFailure(t *testing.T) {
	service := newTestService(enabledBackupRepo(t))
	service.SetJobEnqueuer(&fakeJobEnqueuer{createErr: errors.New("db down")})
	if _, err := service.RunNow(); err == nil {
		t.Fatalf("expected the enqueue failure")
	}
}
