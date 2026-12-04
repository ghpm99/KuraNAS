package backup

import (
	"database/sql"
	"testing"

	"nas-go/api/internal/testutil"
)

func TestCountPendingFilesOnlyCountsFilesUnderTheGivenRoots_Postgres(t *testing.T) {
	repository := NewRepository(testutil.NewPostgresDB(t, "kuranas_backup_pending_it"))
	err := repository.GetDbContext().ExecTx(func(tx *sql.Tx) error {
		if _, execErr := tx.Exec(`TRUNCATE home_file RESTART IDENTITY CASCADE`); execErr != nil {
			return execErr
		}
		_, execErr := tx.Exec(`INSERT INTO home_file (name, path, parent_path, format, size, updated_at, created_at, type, checksum, last_backup) VALUES
			('new.txt', '/data/main/new.txt', '/data/main', '.txt', 1, now(), now(), 2, '', NULL),
			('changed.txt', '/data/main/sub/changed.txt', '/data/main/sub', '.txt', 1, now(), now(), 2, '', now() - interval '1 day'),
			('done.txt', '/data/main/done.txt', '/data/main', '.txt', 1, now() - interval '2 days', now(), 2, '', now()),
			('windows.txt', 'D:\Midia\windows.txt', 'D:\Midia', '.txt', 1, now(), now(), 2, '', NULL),
			('neighbor.txt', '/data/main2/neighbor.txt', '/data/main2', '.txt', 1, now(), now(), 2, '', NULL),
			('offline.txt', '/data/offline/offline.txt', '/data/offline', '.txt', 1, now(), now(), 2, '', NULL)`)
		return execErr
	})
	if err != nil {
		t.Fatalf("seed: %v", err)
	}

	pending, err := repository.CountPendingFiles([]string{"/data/main", `D:\Midia`})
	if err != nil {
		t.Fatalf("CountPendingFiles: %v", err)
	}
	if pending != 3 {
		t.Fatalf("pending = %d, want 3 (new, changed and the windows file; not done, the neighbor or the offline root)", pending)
	}

	noRoots, err := repository.CountPendingFiles([]string{})
	if err != nil || noRoots != 0 {
		t.Fatalf("without roots pending = %d err %v, want 0", noRoots, err)
	}
}
