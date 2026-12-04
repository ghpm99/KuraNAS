package backup

import (
	"database/sql"
	"testing"

	"nas-go/api/internal/testutil"
)

func TestListColdFilesReturnsOnlyLiveFilesWithPhysicalPath_Postgres(t *testing.T) {
	repository := NewRepository(testutil.NewPostgresDB(t, "kuranas_backup_cold_it"))

	const pathPrefix = "/backup-cold-it"
	seeds := []struct {
		name         string
		physicalPath string
		isDeleted    bool
	}{
		{"hot.mkv", "", false},
		{"cold.mkv", "/cold/cold.mkv", false},
		{"cold-deleted.mkv", "/cold/cold-deleted.mkv", true},
	}

	err := repository.GetDbContext().ExecTx(func(tx *sql.Tx) error {
		if _, execErr := tx.Exec(`DELETE FROM home_file WHERE path LIKE $1`, pathPrefix+"/%"); execErr != nil {
			return execErr
		}
		for _, seed := range seeds {
			_, execErr := tx.Exec(
				`INSERT INTO home_file (name, path, parent_path, format, size, updated_at, created_at, type, checksum, deleted_at, physical_path)
				VALUES ($1, $2, $3, '.mkv', 1, now(), now(), 2, '', CASE WHEN $4 THEN now() END, NULLIF($5, ''))`,
				seed.name, pathPrefix+"/"+seed.name, pathPrefix, seed.isDeleted, seed.physicalPath,
			)
			if execErr != nil {
				return execErr
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("seed: %v", err)
	}
	t.Cleanup(func() {
		_ = repository.GetDbContext().ExecTx(func(tx *sql.Tx) error {
			_, execErr := tx.Exec(`DELETE FROM home_file WHERE path LIKE $1`, pathPrefix+"/%")
			return execErr
		})
	})

	coldFiles, err := repository.ListColdFiles()
	if err != nil {
		t.Fatalf("ListColdFiles: %v", err)
	}

	seededColdFiles := 0
	for _, coldFile := range coldFiles {
		if coldFile.LogicalPath == pathPrefix+"/cold.mkv" {
			seededColdFiles++
			if coldFile.PhysicalPath != "/cold/cold.mkv" {
				t.Fatalf("unexpected physical path: %+v", coldFile)
			}
		}
		if coldFile.LogicalPath == pathPrefix+"/hot.mkv" || coldFile.LogicalPath == pathPrefix+"/cold-deleted.mkv" {
			t.Fatalf("hot or deleted file leaked into cold list: %+v", coldFile)
		}
	}
	if seededColdFiles != 1 {
		t.Fatalf("expected the live cold file exactly once, got %+v", coldFiles)
	}
}
