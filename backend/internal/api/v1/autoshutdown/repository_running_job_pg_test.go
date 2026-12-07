package autoshutdown

import (
	"database/sql"
	"testing"
	"time"

	"nas-go/api/internal/testutil"
)

func TestGetRunningJobTypeFindsRunningBackup_Postgres(t *testing.T) {
	repository := NewRepository(testutil.NewPostgresDB(t, "kuranas_autoshutdown_it"))

	var jobID int
	err := repository.GetDbContext().ExecTx(func(tx *sql.Tx) error {
		if _, execErr := tx.Exec(`DELETE FROM worker_job WHERE status = 'running'`); execErr != nil {
			return execErr
		}
		return tx.QueryRow(`INSERT INTO worker_job (type, priority, status) VALUES ('backup_run', 'low', 'running') RETURNING id`).Scan(&jobID)
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = repository.GetDbContext().ExecTx(func(tx *sql.Tx) error {
			_, execErr := tx.Exec(`DELETE FROM worker_job WHERE id = $1`, jobID)
			return execErr
		})
	})

	activity := NewRunningJobActivity(repository)
	reasonKey, isActive, err := activity.ActiveReasonKey(time.Now())
	if err != nil || !isActive || reasonKey != postponedBackupKey {
		t.Fatalf("expected backup reason, got %q %v %v", reasonKey, isActive, err)
	}

	err = repository.GetDbContext().ExecTx(func(tx *sql.Tx) error {
		_, execErr := tx.Exec(`UPDATE worker_job SET status = 'completed' WHERE id = $1`, jobID)
		return execErr
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, isActive, err = activity.ActiveReasonKey(time.Now()); err != nil || isActive {
		t.Fatalf("expected inactive after completion, got %v %v", isActive, err)
	}
}
