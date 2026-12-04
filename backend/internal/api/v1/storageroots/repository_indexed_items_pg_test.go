package storageroots

import (
	"database/sql"
	"testing"

	"nas-go/api/internal/testutil"
)

func TestPostgres_CountIndexedItemsCountsOnlyActiveRowsInsideTheRoot(t *testing.T) {
	repo := NewRepository(testutil.NewPostgresDB(t, "kuranas_storageroots_it"))
	err := repo.DbContext.ExecTx(func(tx *sql.Tx) error {
		if _, execErr := tx.Exec("TRUNCATE home_file, storage_root RESTART IDENTITY CASCADE"); execErr != nil {
			return execErr
		}
		_, execErr := tx.Exec(`INSERT INTO home_file (name, path, parent_path, format, size, updated_at, created_at, type, checksum, deleted_at) VALUES
			('a', '/data/a', '/data', '', 0, NOW(), NOW(), 1, '', NULL),
			('sub', '/data/a/sub', '/data/a', '', 0, NOW(), NOW(), 1, '', NULL),
			('one.txt', '/data/a/one.txt', '/data/a', '.txt', 1, NOW(), NOW(), 2, 'c1', NULL),
			('two.txt', '/data/a/sub/two.txt', '/data/a/sub', '.txt', 1, NOW(), NOW(), 2, 'c2', NULL),
			('gone.txt', '/data/a/gone.txt', '/data/a', '.txt', 1, NOW(), NOW(), 2, 'c3', NOW()),
			('gonedir', '/data/a/gonedir', '/data/a', '', 0, NOW(), NOW(), 1, '', NOW()),
			('a2', '/data/a2', '/data', '', 0, NOW(), NOW(), 1, '', NULL),
			('other.txt', '/data/a2/other.txt', '/data/a2', '.txt', 1, NOW(), NOW(), 2, 'c4', NULL)`)
		return execErr
	})
	if err != nil {
		t.Fatalf("seed: %v", err)
	}

	counts, err := repo.CountIndexedItems("/data/a")
	if err != nil {
		t.Fatalf("CountIndexedItems: %v", err)
	}
	if counts.Files != 2 || counts.Folders != 1 {
		t.Fatalf("counts = %+v, want 2 files and 1 folder", counts)
	}

	empty, err := repo.CountIndexedItems("/data/none")
	if err != nil || empty.Files != 0 || empty.Folders != 0 {
		t.Fatalf("empty = %+v, %v", empty, err)
	}
}
