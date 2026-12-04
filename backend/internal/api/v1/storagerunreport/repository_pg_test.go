package storagerunreport

import (
	"database/sql"
	"testing"
	"time"

	"nas-go/api/internal/testutil"
	"nas-go/api/internal/worker/runfailure"
)

func insertJob(t *testing.T, repository *Repository, jobType string) int {
	t.Helper()
	var jobID int
	err := repository.DbContext.ExecTx(func(tx *sql.Tx) error {
		return tx.QueryRow(`INSERT INTO worker_job (type, priority, status) VALUES ($1, 'low', 'completed') RETURNING id`, jobType).Scan(&jobID)
	})
	if err != nil {
		t.Fatalf("insert job: %v", err)
	}
	return jobID
}

func TestInsertAndGetLastByKindReturnsLatestOfEachKind_Postgres(t *testing.T) {
	repository := NewRepository(testutil.NewPostgresDB(t, "kuranas_storage_run_report_it"))
	if err := repository.DbContext.ExecTx(func(tx *sql.Tx) error {
		_, err := tx.Exec(`DELETE FROM storage_run_report`)
		return err
	}); err != nil {
		t.Fatalf("clean: %v", err)
	}

	endedAt := time.Now().UTC().Truncate(time.Second)
	olderBackupID := insertJob(t, repository, "backup_run")
	newerBackupID := insertJob(t, repository, "backup_run")
	tieringID := insertJob(t, repository, "tier_migration")

	reports := []ReportModel{
		{JobID: olderBackupID, RunKind: RunKindBackup, Outcome: OutcomeCompleted, StartedAt: endedAt.Add(-3 * time.Hour), EndedAt: endedAt.Add(-2 * time.Hour), Copied: 1},
		{
			JobID: newerBackupID, RunKind: RunKindBackup, Outcome: OutcomeCompletedWithFailures,
			StartedAt: endedAt.Add(-time.Minute), EndedAt: endedAt, Copied: 5, Versioned: 2, Purged: 1, Failures: 1,
			FailedItems: []runfailure.FailedItem{{Path: "/fotos/a.jpg", ReasonKey: runfailure.ReasonNoSpace}},
		},
		{JobID: tieringID, RunKind: RunKindTiering, Outcome: OutcomeFailed, StartedAt: endedAt.Add(-time.Hour), EndedAt: endedAt.Add(-30 * time.Minute), Demoted: 3, Promoted: 2},
	}
	for _, report := range reports {
		if err := repository.Insert(report); err != nil {
			t.Fatalf("insert: %v", err)
		}
	}

	backupReport, isFound, err := repository.GetLastByKind(RunKindBackup)
	if err != nil || !isFound {
		t.Fatalf("get backup: found=%v err=%v", isFound, err)
	}
	if backupReport.JobID != newerBackupID || backupReport.Copied != 5 || backupReport.Versioned != 2 || backupReport.Purged != 1 {
		t.Fatalf("latest backup = %+v", backupReport)
	}
	if len(backupReport.FailedItems) != 1 || backupReport.FailedItems[0].Path != "/fotos/a.jpg" || backupReport.FailedItems[0].ReasonKey != runfailure.ReasonNoSpace {
		t.Fatalf("failed items = %+v", backupReport.FailedItems)
	}

	tieringReport, isFound, err := repository.GetLastByKind(RunKindTiering)
	if err != nil || !isFound {
		t.Fatalf("get tiering: found=%v err=%v", isFound, err)
	}
	if tieringReport.JobID != tieringID || tieringReport.Demoted != 3 || tieringReport.Promoted != 2 || tieringReport.Outcome != OutcomeFailed {
		t.Fatalf("latest tiering = %+v", tieringReport)
	}
	if len(tieringReport.FailedItems) != 0 {
		t.Fatalf("tiering failed items = %+v", tieringReport.FailedItems)
	}
}

func TestGetLastByKindWithoutReportsIsNotFound_Postgres(t *testing.T) {
	repository := NewRepository(testutil.NewPostgresDB(t, "kuranas_storage_run_report_it"))
	if err := repository.DbContext.ExecTx(func(tx *sql.Tx) error {
		_, err := tx.Exec(`DELETE FROM storage_run_report`)
		return err
	}); err != nil {
		t.Fatalf("clean: %v", err)
	}

	_, isFound, err := repository.GetLastByKind(RunKindBackup)
	if err != nil || isFound {
		t.Fatalf("expected not found, got found=%v err=%v", isFound, err)
	}
}
