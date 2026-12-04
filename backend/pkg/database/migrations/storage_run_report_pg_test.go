package migrations_test

import (
	"database/sql"
	"testing"

	"nas-go/api/internal/testutil"
)

func TestStorageRunReportTableAppliesDefaultsAndCascadesOnJobDelete_Postgres(t *testing.T) {
	dbContext := testutil.NewPostgresDB(t, "kuranas_migrations_it")
	var jobID int
	seedErr := dbContext.ExecTx(func(tx *sql.Tx) error {
		if err := tx.QueryRow(`INSERT INTO worker_job (type, priority, status) VALUES ('backup_run', 'low', 'completed') RETURNING id`).Scan(&jobID); err != nil {
			return err
		}
		_, err := tx.Exec(`INSERT INTO storage_run_report (job_id, run_kind, outcome, started_at, ended_at) VALUES ($1, 'backup', 'completed', NOW(), NOW())`, jobID)
		return err
	})
	if seedErr != nil {
		t.Fatalf("seed: %v", seedErr)
	}

	var copied, failures int
	var failedItems string
	row := dbContext.GetDatabase().QueryRow(`SELECT copied, failures, failed_items::text FROM storage_run_report WHERE job_id = $1`, jobID)
	if err := row.Scan(&copied, &failures, &failedItems); err != nil {
		t.Fatalf("select report: %v", err)
	}
	if copied != 0 || failures != 0 || failedItems != "[]" {
		t.Fatalf("defaults = %d, %d, %q", copied, failures, failedItems)
	}

	if _, err := dbContext.GetDatabase().Exec(`DELETE FROM worker_job WHERE id = $1`, jobID); err != nil {
		t.Fatalf("delete job: %v", err)
	}
	var remaining int
	if err := dbContext.GetDatabase().QueryRow(`SELECT COUNT(*) FROM storage_run_report WHERE job_id = $1`, jobID).Scan(&remaining); err != nil {
		t.Fatalf("count: %v", err)
	}
	if remaining != 0 {
		t.Fatalf("report must cascade with its job, %d remain", remaining)
	}
}
