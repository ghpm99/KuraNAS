package indexing

import (
	"database/sql"
	"testing"
	"time"

	"nas-go/api/internal/testutil"
	"nas-go/api/pkg/database"
)

func newIndexingPostgres(t *testing.T) (*Repository, *database.DbContext) {
	t.Helper()
	dbContext := testutil.NewPostgresDB(t, "kuranas_indexing_it")
	err := dbContext.ExecTx(func(tx *sql.Tx) error {
		_, err := tx.Exec(`TRUNCATE worker_step, worker_job, document_text, home_file RESTART IDENTITY CASCADE`)
		return err
	})
	if err != nil {
		t.Fatalf("truncate: %v", err)
	}
	return NewRepository(dbContext), dbContext
}

func seedJob(t *testing.T, dbContext *database.DbContext, jobType string, scope string, status string, endedAt *time.Time) int {
	t.Helper()
	var jobID int
	err := dbContext.ExecTx(func(tx *sql.Tx) error {
		return tx.QueryRow(
			`INSERT INTO worker_job (type, priority, scope, status, ended_at) VALUES ($1, 'normal', $2::json, $3, $4) RETURNING id`,
			jobType, scope, status, endedAt,
		).Scan(&jobID)
	})
	if err != nil {
		t.Fatalf("seed job: %v", err)
	}
	return jobID
}

func seedStep(t *testing.T, dbContext *database.DbContext, jobID int, stepType string, status string) {
	t.Helper()
	err := dbContext.ExecTx(func(tx *sql.Tx) error {
		_, err := tx.Exec(`INSERT INTO worker_step (job_id, type, status) VALUES ($1, $2, $3)`, jobID, stepType, status)
		return err
	})
	if err != nil {
		t.Fatalf("seed step: %v", err)
	}
}

func seedDocument(t *testing.T, dbContext *database.DbContext, name string, format string, updatedAt time.Time) int {
	t.Helper()
	var fileID int
	err := dbContext.ExecTx(func(tx *sql.Tx) error {
		return tx.QueryRow(
			`INSERT INTO home_file (name, path, parent_path, format, size, updated_at, created_at, type, checksum)
			 VALUES ($1::text, '/docs/' || $1::text, '/docs', $2::text, 100, $3::timestamptz, $3::timestamptz, 2, '') RETURNING id`,
			name, format, updatedAt,
		).Scan(&fileID)
	})
	if err != nil {
		t.Fatalf("seed document: %v", err)
	}
	return fileID
}

func TestGetFullScanState_Postgres(t *testing.T) {
	repository, dbContext := newIndexingPostgres(t)

	emptyState, err := repository.GetFullScanState()
	if err != nil {
		t.Fatal(err)
	}
	if emptyState.ActiveJobID != nil || emptyState.LastFinishedAt != nil || emptyState.LastFinishedStatus != nil {
		t.Fatalf("empty database should give all nil: %+v", emptyState)
	}

	oldEnd := time.Now().Add(-3 * time.Hour).UTC()
	recentEnd := time.Now().Add(-1 * time.Hour).UTC()
	seedJob(t, dbContext, "startup_scan", `{"root":"/data"}`, "completed", &oldEnd)
	seedJob(t, dbContext, "reindex_folder", `{"reindex_key":"all"}`, "partial_fail", &recentEnd)
	seedJob(t, dbContext, "fs_event", `{"path":"/data/a.txt"}`, "failed", &recentEnd)
	seedJob(t, dbContext, "reindex_folder", `{"reindex_key":"folder:4"}`, "running", nil)
	seedJob(t, dbContext, "fs_event", `{"file_id":3}`, "queued", nil)

	finishedState, err := repository.GetFullScanState()
	if err != nil {
		t.Fatal(err)
	}
	if finishedState.ActiveJobID != nil {
		t.Errorf("per-file and per-folder jobs must not count as active: %d", *finishedState.ActiveJobID)
	}
	if finishedState.LastFinishedStatus == nil || *finishedState.LastFinishedStatus != "partial_fail" {
		t.Errorf("last status = %v, want partial_fail", finishedState.LastFinishedStatus)
	}
	if finishedState.LastFinishedAt == nil || finishedState.LastFinishedAt.Sub(recentEnd).Abs() > time.Second {
		t.Errorf("last finished at = %v, want %v", finishedState.LastFinishedAt, recentEnd)
	}

	firstActiveID := seedJob(t, dbContext, "fs_event", `{"root":"/data"}`, "running", nil)
	seedJob(t, dbContext, "reindex_folder", `{"reindex_key":"all"}`, "queued", nil)

	activeState, err := repository.GetFullScanState()
	if err != nil {
		t.Fatal(err)
	}
	if activeState.ActiveJobID == nil || *activeState.ActiveJobID != firstActiveID {
		t.Errorf("active job = %v, want %d", activeState.ActiveJobID, firstActiveID)
	}
}

func TestCountPendingStages_Postgres(t *testing.T) {
	repository, dbContext := newIndexingPostgres(t)

	jobID := seedJob(t, dbContext, "startup_scan", `{"root":"/data"}`, "running", nil)
	seedStep(t, dbContext, jobID, "checksum", "queued")
	seedStep(t, dbContext, jobID, "checksum", "running")
	seedStep(t, dbContext, jobID, "checksum", "completed")
	seedStep(t, dbContext, jobID, "metadata", "queued")
	seedStep(t, dbContext, jobID, "thumbnail", "running")
	seedStep(t, dbContext, jobID, "thumbnail", "failed")

	now := time.Now().UTC()
	seedDocument(t, dbContext, "new.pdf", ".pdf", now)
	indexedID := seedDocument(t, dbContext, "indexed.pdf", ".pdf", now)
	staleID := seedDocument(t, dbContext, "stale.pdf", ".pdf", now)
	seedDocument(t, dbContext, "photo.jpg", ".jpg", now)
	err := dbContext.ExecTx(func(tx *sql.Tx) error {
		if _, err := tx.Exec(`INSERT INTO document_text (file_id, source_updated_at, state) VALUES ($1, $2, 'indexed')`, indexedID, now); err != nil {
			return err
		}
		_, err := tx.Exec(`INSERT INTO document_text (file_id, source_updated_at, state) VALUES ($1, $2, 'indexed')`, staleID, now.Add(-time.Hour))
		return err
	})
	if err != nil {
		t.Fatalf("seed document_text: %v", err)
	}

	pendingStages, err := repository.CountPendingStages()
	if err != nil {
		t.Fatal(err)
	}
	expected := PendingStagesDto{Checksum: 2, Metadata: 1, Thumbnail: 1, DocumentText: 2}
	if pendingStages != expected {
		t.Errorf("pending stages = %+v, want %+v", pendingStages, expected)
	}
}

func TestCountPendingStagesOnEmptyDatabase_Postgres(t *testing.T) {
	repository, _ := newIndexingPostgres(t)

	pendingStages, err := repository.CountPendingStages()
	if err != nil {
		t.Fatal(err)
	}
	if pendingStages != (PendingStagesDto{}) {
		t.Errorf("pending stages = %+v, want zeros", pendingStages)
	}
}
