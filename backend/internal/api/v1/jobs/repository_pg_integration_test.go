package jobs_test

import (
	"database/sql"
	"testing"

	"nas-go/api/internal/api/v1/jobs"
	"nas-go/api/internal/testutil"
	"nas-go/api/pkg/database"
)

func truncateWorkerTables(t *testing.T, ctx *database.DbContext) {
	t.Helper()
	if err := ctx.ExecTx(func(tx *sql.Tx) error {
		_, e := tx.Exec("TRUNCATE worker_step, worker_job RESTART IDENTITY CASCADE")
		return e
	}); err != nil {
		t.Fatalf("truncate worker tables: %v", err)
	}
}

// TestCreateStepWithoutPayload_Postgres reproduces the production failure where
// enqueuing the ai_playlist_cluster job died with
// "pq: sintaxe de entrada inválida para o tipo de dados json".
//
// That step carries no payload, so StepModel.Payload was a nil []byte. lib/pq
// encodes a nil/empty []byte as the empty string "" rather than SQL NULL, and
// the payload JSON column rejects "" as invalid JSON. The expected behaviour is
// that a payload-less step persists with payload (and depends_on) as NULL.
func TestCreateStepWithoutPayload_Postgres(t *testing.T) {
	dbCtx := testutil.NewPostgresDB(t, "kuranas_jobs_it")
	truncateWorkerTables(t, dbCtx)

	repo := jobs.NewRepository(dbCtx)

	var created jobs.StepModel
	err := dbCtx.ExecTx(func(tx *sql.Tx) error {
		job, jobErr := repo.CreateJob(tx, jobs.JobModel{
			Type:     "ai_playlist_cluster",
			Priority: "low",
			Scope:    []byte("{}"),
			Status:   "queued",
		})
		if jobErr != nil {
			return jobErr
		}

		step, stepErr := repo.CreateStep(tx, jobs.StepModel{
			JobID:       job.ID,
			Type:        "ai_playlist_cluster",
			Status:      "queued",
			MaxAttempts: 1,
			// DependsOn and Payload intentionally left as nil []byte — this is
			// exactly how enqueueAIPlaylistClusterJob plans the step.
		})
		if stepErr != nil {
			return stepErr
		}
		created = step
		return nil
	})
	if err != nil {
		t.Fatalf("CreateStep without payload must succeed, got: %v", err)
	}

	var payload sql.NullString
	var dependsOn sql.NullString
	readErr := dbCtx.QueryTx(func(tx *sql.Tx) error {
		return tx.QueryRow(
			"SELECT payload, depends_on FROM worker_step WHERE id = $1",
			created.ID,
		).Scan(&payload, &dependsOn)
	})
	if readErr != nil {
		t.Fatalf("read back step: %v", readErr)
	}

	if payload.Valid {
		t.Fatalf("expected payload to persist as NULL, got %q", payload.String)
	}
	if dependsOn.Valid {
		t.Fatalf("expected depends_on to persist as NULL, got %q", dependsOn.String)
	}
}

func TestListJobsOrdering_Postgres(t *testing.T) {
	dbCtx := testutil.NewPostgresDB(t, "kuranas_jobs_it")
	truncateWorkerTables(t, dbCtx)
	repo := jobs.NewRepository(dbCtx)

	seededStatuses := []string{"completed", "queued", "running", "failed", "queued", "running", "completed"}
	err := dbCtx.ExecTx(func(tx *sql.Tx) error {
		for _, status := range seededStatuses {
			if _, jobErr := repo.CreateJob(tx, jobs.JobModel{Type: "startup_scan", Priority: "low", Scope: []byte("{}"), Status: status}); jobErr != nil {
				return jobErr
			}
		}
		_, updateErr := tx.Exec("UPDATE worker_job SET created_at = '2026-01-01T00:00:00Z'")
		return updateErr
	})
	if err != nil {
		t.Fatalf("seed jobs: %v", err)
	}

	listIDs := func(filter jobs.JobFilter) []int {
		page, listErr := repo.ListJobs(filter, 1, 20)
		if listErr != nil {
			t.Fatalf("ListJobs: %v", listErr)
		}
		ids := make([]int, 0, len(page.Items))
		for _, job := range page.Items {
			ids = append(ids, job.ID)
		}
		return ids
	}

	assertIDs := func(label string, actual []int, expected []int) {
		t.Helper()
		if len(actual) != len(expected) {
			t.Fatalf("%s: expected %v, got %v", label, expected, actual)
		}
		for index := range expected {
			if actual[index] != expected[index] {
				t.Fatalf("%s: expected %v, got %v", label, expected, actual)
			}
		}
	}

	assertIDs("default order", listIDs(jobs.JobFilter{}), []int{6, 3, 5, 2, 7, 4, 1})
	assertIDs("created_at desc", listIDs(jobs.JobFilter{IsChronological: true}), []int{7, 6, 5, 4, 3, 2, 1})
	assertIDs("created_at asc", listIDs(jobs.JobFilter{IsChronological: true, IsAscending: true}), []int{1, 2, 3, 4, 5, 6, 7})
}

func TestCancelActiveJob_Postgres(t *testing.T) {
	dbCtx := testutil.NewPostgresDB(t, "kuranas_jobs_it")
	truncateWorkerTables(t, dbCtx)
	repo := jobs.NewRepository(dbCtx)

	jobIDsByStatus := map[string]int{}
	err := dbCtx.ExecTx(func(tx *sql.Tx) error {
		for _, status := range []string{"queued", "running", "completed", "partial_fail", "failed", "canceled"} {
			createdJob, jobErr := repo.CreateJob(tx, jobs.JobModel{Type: "startup_scan", Priority: "low", Scope: []byte("{}"), Status: status})
			if jobErr != nil {
				return jobErr
			}
			jobIDsByStatus[status] = createdJob.ID
		}
		return nil
	})
	if err != nil {
		t.Fatalf("seed jobs: %v", err)
	}

	for _, activeStatus := range []string{"queued", "running"} {
		wasCanceled, cancelErr := repo.CancelActiveJob(jobIDsByStatus[activeStatus])
		if cancelErr != nil || !wasCanceled {
			t.Fatalf("expected %s job to be canceled, got %v / %v", activeStatus, wasCanceled, cancelErr)
		}
		canceledJob, getErr := repo.GetJobByID(jobIDsByStatus[activeStatus])
		if getErr != nil {
			t.Fatalf("GetJobByID: %v", getErr)
		}
		if canceledJob.Status != "canceled" || !canceledJob.CancelRequested || canceledJob.EndedAt == nil {
			t.Fatalf("unexpected canceled %s job: %+v", activeStatus, canceledJob)
		}
	}

	for _, terminalStatus := range []string{"completed", "partial_fail", "failed"} {
		wasCanceled, cancelErr := repo.CancelActiveJob(jobIDsByStatus[terminalStatus])
		if cancelErr != nil || wasCanceled {
			t.Fatalf("expected %s job to be left untouched, got %v / %v", terminalStatus, wasCanceled, cancelErr)
		}
		untouchedJob, getErr := repo.GetJobByID(jobIDsByStatus[terminalStatus])
		if getErr != nil {
			t.Fatalf("GetJobByID: %v", getErr)
		}
		if untouchedJob.Status != terminalStatus || untouchedJob.CancelRequested {
			t.Fatalf("terminal %s job changed: %+v", terminalStatus, untouchedJob)
		}
	}
}

func TestGetStepsByJobIDs_Postgres(t *testing.T) {
	dbCtx := testutil.NewPostgresDB(t, "kuranas_jobs_it")
	truncateWorkerTables(t, dbCtx)
	repo := jobs.NewRepository(dbCtx)

	jobIDs := make([]int, 0, 3)
	err := dbCtx.ExecTx(func(tx *sql.Tx) error {
		for range 3 {
			job, jobErr := repo.CreateJob(tx, jobs.JobModel{Type: "startup_scan", Priority: "low", Scope: []byte("{}"), Status: "queued"})
			if jobErr != nil {
				return jobErr
			}
			jobIDs = append(jobIDs, job.ID)
		}
		for _, stepSeed := range []struct {
			jobID    int
			stepType string
		}{
			{jobIDs[0], "checksum"},
			{jobIDs[1], "metadata"},
			{jobIDs[0], "thumbnail"},
			{jobIDs[1], "checksum"},
			{jobIDs[0], "metadata"},
		} {
			if _, stepErr := repo.CreateStep(tx, jobs.StepModel{JobID: stepSeed.jobID, Type: stepSeed.stepType, Status: "queued", MaxAttempts: 3}); stepErr != nil {
				return stepErr
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("seed jobs and steps: %v", err)
	}

	stepsByJobID, err := repo.GetStepsByJobIDs(jobIDs)
	if err != nil {
		t.Fatalf("GetStepsByJobIDs: %v", err)
	}

	if len(stepsByJobID[jobIDs[2]]) != 0 {
		t.Fatalf("job without steps must have no entries, got %v", stepsByJobID[jobIDs[2]])
	}
	for _, jobID := range jobIDs[:2] {
		perJobSteps, perJobErr := repo.GetStepsByJobID(jobID)
		if perJobErr != nil {
			t.Fatalf("GetStepsByJobID(%d): %v", jobID, perJobErr)
		}
		batchSteps := stepsByJobID[jobID]
		if len(batchSteps) != len(perJobSteps) || len(batchSteps) == 0 {
			t.Fatalf("job %d: expected %d steps, got %d", jobID, len(perJobSteps), len(batchSteps))
		}
		for index := range perJobSteps {
			if batchSteps[index].ID != perJobSteps[index].ID || batchSteps[index].JobID != jobID {
				t.Fatalf("job %d: step order differs at %d: batch %+v, per-job %+v", jobID, index, batchSteps[index], perJobSteps[index])
			}
		}
	}

	emptyResult, err := repo.GetStepsByJobIDs(nil)
	if err != nil || len(emptyResult) != 0 {
		t.Fatalf("expected empty map without error for no ids, got %v, %v", emptyResult, err)
	}
}
