package jobs_test

import (
	"database/sql"
	"testing"
	"time"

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

func TestDeleteExpiredFinishedJobs_Postgres(t *testing.T) {
	dbCtx := testutil.NewPostgresDB(t, "kuranas_jobs_it")
	truncateWorkerTables(t, dbCtx)
	repo := jobs.NewRepository(dbCtx)

	insertJob := func(status string, endedAgo string, createdAgo string) int {
		var jobID int
		err := dbCtx.ExecTx(func(tx *sql.Tx) error {
			endedAt := "NULL"
			if endedAgo != "" {
				endedAt = "NOW() - INTERVAL '" + endedAgo + "'"
			}
			if scanErr := tx.QueryRow(
				"INSERT INTO worker_job (type, priority, scope, status, created_at, ended_at) VALUES ('backup_run', 'low', '{}', $1, NOW() - INTERVAL '"+createdAgo+"', "+endedAt+") RETURNING id",
				status,
			).Scan(&jobID); scanErr != nil {
				return scanErr
			}
			_, stepErr := tx.Exec("INSERT INTO worker_step (job_id, type, status) VALUES ($1, 'backup_run', 'queued')", jobID)
			return stepErr
		})
		if err != nil {
			t.Fatalf("seed job: %v", err)
		}
		return jobID
	}

	oldCompleted := insertJob("completed", "31 days", "32 days")
	oldFailed := insertJob("failed", "40 days", "40 days")
	oldCanceled := insertJob("canceled", "35 days", "36 days")
	oldPartialFail := insertJob("partial_fail", "50 days", "50 days")
	oldWithoutEndedAt := insertJob("failed", "", "45 days")
	recentCompleted := insertJob("completed", "29 days", "30 days")
	recentWithoutEndedAt := insertJob("failed", "", "5 days")
	oldRunning := insertJob("running", "", "60 days")
	oldQueued := insertJob("queued", "", "60 days")

	deletedJobs, err := repo.DeleteExpiredFinishedJobs()
	if err != nil {
		t.Fatalf("DeleteExpiredFinishedJobs: %v", err)
	}
	if deletedJobs != 5 {
		t.Fatalf("expected 5 deleted jobs, got %d", deletedJobs)
	}

	jobExists := func(jobID int) bool {
		var count int
		if queryErr := dbCtx.QueryTx(func(tx *sql.Tx) error {
			return tx.QueryRow("SELECT COUNT(*) FROM worker_job WHERE id = $1", jobID).Scan(&count)
		}); queryErr != nil {
			t.Fatalf("count job: %v", queryErr)
		}
		return count == 1
	}
	stepCount := func(jobID int) int {
		var count int
		if queryErr := dbCtx.QueryTx(func(tx *sql.Tx) error {
			return tx.QueryRow("SELECT COUNT(*) FROM worker_step WHERE job_id = $1", jobID).Scan(&count)
		}); queryErr != nil {
			t.Fatalf("count steps: %v", queryErr)
		}
		return count
	}

	for _, expiredID := range []int{oldCompleted, oldFailed, oldCanceled, oldPartialFail, oldWithoutEndedAt} {
		if jobExists(expiredID) || stepCount(expiredID) != 0 {
			t.Fatalf("expired job %d and its steps must be deleted", expiredID)
		}
	}
	for _, keptID := range []int{recentCompleted, recentWithoutEndedAt, oldRunning, oldQueued} {
		if !jobExists(keptID) || stepCount(keptID) != 1 {
			t.Fatalf("job %d and its steps must be kept", keptID)
		}
	}
}

func TestDeleteExpiredFinishedJobsDetachesReferencingTables_Postgres(t *testing.T) {
	dbCtx := testutil.NewPostgresDB(t, "kuranas_jobs_it")
	truncateWorkerTables(t, dbCtx)
	repo := jobs.NewRepository(dbCtx)

	var jobID int
	err := dbCtx.ExecTx(func(tx *sql.Tx) error {
		if scanErr := tx.QueryRow(
			"INSERT INTO worker_job (type, priority, scope, status, created_at, ended_at) VALUES ('takeout_import', 'low', '{}', 'completed', NOW() - INTERVAL '90 days', NOW() - INTERVAL '90 days') RETURNING id",
		).Scan(&jobID); scanErr != nil {
			return scanErr
		}
		_, insertErr := tx.Exec("INSERT INTO ingest_download (job_id, url, preset, target_root_id, target_root_name) VALUES ($1, 'u', 'p', 1, 'r')", jobID)
		return insertErr
	})
	if err != nil {
		t.Fatalf("seed referenced job: %v", err)
	}

	if _, err := repo.DeleteExpiredFinishedJobs(); err != nil {
		t.Fatalf("referenced job deletion must succeed: %v", err)
	}

	var referencedJobID sql.NullInt64
	if queryErr := dbCtx.QueryTx(func(tx *sql.Tx) error {
		return tx.QueryRow("SELECT job_id FROM ingest_download").Scan(&referencedJobID)
	}); queryErr != nil {
		t.Fatalf("read ingest_download: %v", queryErr)
	}
	if referencedJobID.Valid {
		t.Fatalf("ingest_download.job_id must be NULL after job deletion")
	}
}

func TestEntityIDsByJobIDs_Postgres(t *testing.T) {
	dbCtx := testutil.NewPostgresDB(t, "kuranas_jobs_it")
	truncateWorkerTables(t, dbCtx)
	repo := jobs.NewRepository(dbCtx)

	var takeoutJobID, downloadJobID, plainJobID, takeoutImportID, downloadID int
	err := dbCtx.ExecTx(func(tx *sql.Tx) error {
		createJob := func(jobType string) (int, error) {
			created, createErr := repo.CreateJob(tx, jobs.JobModel{Type: jobType, Priority: "low", Scope: []byte("{}"), Status: "queued"})
			return created.ID, createErr
		}
		var createErr error
		if takeoutJobID, createErr = createJob("takeout_import"); createErr != nil {
			return createErr
		}
		if downloadJobID, createErr = createJob("remote_fetch"); createErr != nil {
			return createErr
		}
		if plainJobID, createErr = createJob("backup_run"); createErr != nil {
			return createErr
		}
		if createErr = tx.QueryRow(`INSERT INTO takeout_import (job_id, file_name, size, state) VALUES ($1, 'a.zip', 1, 'queued') RETURNING id`, takeoutJobID).Scan(&takeoutImportID); createErr != nil {
			return createErr
		}
		return tx.QueryRow(`INSERT INTO ingest_download (job_id, url, preset, target_root_id, target_root_name, subfolder, state) VALUES ($1, 'https://x', 'video', 1, 'r', '', 'queued') RETURNING id`, downloadJobID).Scan(&downloadID)
	})
	if err != nil {
		t.Fatalf("seed: %v", err)
	}

	allJobIDs := []int{takeoutJobID, downloadJobID, plainJobID}
	takeoutImports, err := repo.GetTakeoutImportIDsByJobIDs(allJobIDs)
	if err != nil {
		t.Fatalf("GetTakeoutImportIDsByJobIDs: %v", err)
	}
	if len(takeoutImports) != 1 || takeoutImports[takeoutJobID] != takeoutImportID {
		t.Fatalf("unexpected takeout imports: %v", takeoutImports)
	}
	downloads, err := repo.GetIngestDownloadIDsByJobIDs(allJobIDs)
	if err != nil {
		t.Fatalf("GetIngestDownloadIDsByJobIDs: %v", err)
	}
	if len(downloads) != 1 || downloads[downloadJobID] != downloadID {
		t.Fatalf("unexpected downloads: %v", downloads)
	}
	emptyLookup, err := repo.GetTakeoutImportIDsByJobIDs(nil)
	if err != nil || len(emptyLookup) != 0 {
		t.Fatalf("expected empty lookup, got %v %v", emptyLookup, err)
	}
}

func TestClaimJobAndStep_Postgres(t *testing.T) {
	dbCtx := testutil.NewPostgresDB(t, "kuranas_jobs_it")
	truncateWorkerTables(t, dbCtx)

	repo := jobs.NewRepository(dbCtx)

	var createdJob jobs.JobModel
	var createdStep jobs.StepModel
	err := dbCtx.ExecTx(func(tx *sql.Tx) error {
		var createErr error
		createdJob, createErr = repo.CreateJob(tx, jobs.JobModel{
			Type: "startup_scan", Priority: "low", Scope: []byte("{}"), Status: "queued",
		})
		if createErr != nil {
			return createErr
		}
		createdStep, createErr = repo.CreateStep(tx, jobs.StepModel{
			JobID: createdJob.ID, Type: "scan_filesystem", Status: "queued", MaxAttempts: 2,
		})
		return createErr
	})
	if err != nil {
		t.Fatalf("seed job and step: %v", err)
	}

	startedAt := time.Now()
	claim := func(claimFn func(tx *sql.Tx) (bool, error)) bool {
		t.Helper()
		var claimed bool
		if txErr := dbCtx.ExecTx(func(tx *sql.Tx) error {
			var claimErr error
			claimed, claimErr = claimFn(tx)
			return claimErr
		}); txErr != nil {
			t.Fatalf("claim transaction failed: %v", txErr)
		}
		return claimed
	}

	claimJob := func(tx *sql.Tx) (bool, error) {
		return repo.ClaimJob(tx, createdJob.ID, "queued", startedAt)
	}
	if !claim(claimJob) {
		t.Fatalf("first job claim must succeed")
	}
	if claim(claimJob) {
		t.Fatalf("second job claim must fail once the job is running")
	}

	claimStep := func(tx *sql.Tx) (bool, error) {
		return repo.ClaimStep(tx, createdStep.ID, "queued", 1, startedAt)
	}
	if !claim(claimStep) {
		t.Fatalf("first step claim must succeed")
	}
	if claim(claimStep) {
		t.Fatalf("second step claim must fail once the step is running")
	}

	storedJob, err := repo.GetJobByID(createdJob.ID)
	if err != nil {
		t.Fatalf("read job: %v", err)
	}
	if storedJob.Status != "running" || storedJob.StartedAt == nil {
		t.Fatalf("job must be running with started_at, got %q %v", storedJob.Status, storedJob.StartedAt)
	}
	steps, err := repo.GetStepsByJobID(createdJob.ID)
	if err != nil || len(steps) != 1 {
		t.Fatalf("read steps: %d %v", len(steps), err)
	}
	if steps[0].Status != "running" || steps[0].Attempts != 1 || steps[0].StartedAt == nil {
		t.Fatalf("step must be running, attempts 1, started_at set, got %+v", steps[0])
	}
}
