package engine

import (
	"database/sql"
	"sync"
	"testing"

	"nas-go/api/internal/api/v1/jobs"
	"nas-go/api/internal/testutil"
	"nas-go/api/pkg/database"
)

func truncateRetryWorkerTables(t *testing.T, dbContext *database.DbContext) {
	t.Helper()
	err := dbContext.ExecTx(func(tx *sql.Tx) error {
		_, execErr := tx.Exec("TRUNCATE worker_step, worker_job RESTART IDENTITY CASCADE")
		return execErr
	})
	if err != nil {
		t.Fatalf("truncate worker tables: %v", err)
	}
}

func TestJobRetryLauncherConcurrentRetriesCreateOneJob_Postgres(t *testing.T) {
	dbContext := testutil.NewPostgresDB(t, "kuranas_job_retry_it")
	truncateRetryWorkerTables(t, dbContext)
	repository := jobs.NewRepository(dbContext)
	launcher := NewJobRetryLauncher(repository)

	failedJob := jobs.JobModel{ID: 1, Type: "backup_run", Priority: "low", Scope: []byte(`{}`)}
	failedSteps := []jobs.StepModel{{ID: 1, Type: "backup_run", MaxAttempts: 1, Payload: []byte(`{"x":1}`)}}

	const concurrentRetries = 5
	jobIDs := make([]int, concurrentRetries)
	var group sync.WaitGroup
	for retryIndex := 0; retryIndex < concurrentRetries; retryIndex++ {
		group.Add(1)
		go func() {
			defer group.Done()
			jobID, err := launcher.LaunchRetry(failedJob, failedSteps)
			if err != nil {
				t.Errorf("retry failed: %v", err)
			}
			jobIDs[retryIndex] = jobID
		}()
	}
	group.Wait()

	for _, jobID := range jobIDs {
		if jobID <= 0 || jobID != jobIDs[0] {
			t.Fatalf("all retries must resolve to one job, got %v", jobIDs)
		}
	}

	createdSteps, err := repository.GetStepsByJobID(jobIDs[0])
	if err != nil || len(createdSteps) != 1 || createdSteps[0].Status != "queued" || string(createdSteps[0].Payload) != `{"x":1}` {
		t.Fatalf("unexpected cloned steps %+v err=%v", createdSteps, err)
	}
}

func TestFindPendingJobIDByTypeAndScope_Postgres(t *testing.T) {
	dbContext := testutil.NewPostgresDB(t, "kuranas_job_retry_find_it")
	truncateRetryWorkerTables(t, dbContext)
	repository := jobs.NewRepository(dbContext)
	launcher := NewJobRetryLauncher(repository)

	if _, hasPending, err := repository.FindPendingJobIDByTypeAndScope("backup_run", []byte(`{}`)); err != nil || hasPending {
		t.Fatalf("expected no pending job, got %v %v", hasPending, err)
	}

	createdJobID, err := launcher.LaunchRetry(
		jobs.JobModel{Type: "backup_run", Priority: "low", Scope: []byte(`{}`)},
		[]jobs.StepModel{{ID: 1, Type: "backup_run", MaxAttempts: 1}},
	)
	if err != nil {
		t.Fatalf("launch: %v", err)
	}

	foundJobID, hasPending, err := repository.FindPendingJobIDByTypeAndScope("backup_run", []byte(`{}`))
	if err != nil || !hasPending || foundJobID != createdJobID {
		t.Fatalf("expected pending job %d, got %d %v %v", createdJobID, foundJobID, hasPending, err)
	}
	if _, hasPending, _ := repository.FindPendingJobIDByTypeAndScope("tier_migration", []byte(`{}`)); hasPending {
		t.Fatal("different type must not match")
	}
	if _, hasPending, _ := repository.FindPendingJobIDByTypeAndScope("backup_run", []byte(`{"root":"/x"}`)); hasPending {
		t.Fatal("different scope must not match")
	}
}
