package files

import (
	"database/sql"
	"testing"
	"time"
)

func TestRepositoryGetPathsByFileIDsPostgres(t *testing.T) {
	repo := newTopFilesRepository(t)
	insertedIDs := map[string]int{}
	err := repo.GetDbContext().ExecTx(func(tx *sql.Tx) error {
		deletedAt := any(nil)
		for _, folderName := range []string{"alive-a", "alive-b", "deleted"} {
			if folderName == "deleted" {
				deletedAt = time.Now()
			}
			var folderID int
			scanErr := tx.QueryRow(
				`INSERT INTO home_file (name, path, parent_path, format, size, updated_at, created_at, type, deleted_at)
				 VALUES ($1, $2, '/lib', '', 0, now(), now(), 1, $3) RETURNING id`,
				folderName, "/lib/"+folderName, deletedAt,
			).Scan(&folderID)
			if scanErr != nil {
				return scanErr
			}
			insertedIDs[folderName] = folderID
		}
		return nil
	})
	if err != nil {
		t.Fatalf("insert folders: %v", err)
	}

	pathsByFileID, err := repo.GetPathsByFileIDs([]int{insertedIDs["alive-a"], insertedIDs["alive-b"], insertedIDs["deleted"], 999999})
	if err != nil {
		t.Fatalf("GetPathsByFileIDs: %v", err)
	}
	if len(pathsByFileID) != 2 || pathsByFileID[insertedIDs["alive-a"]] != "/lib/alive-a" || pathsByFileID[insertedIDs["alive-b"]] != "/lib/alive-b" {
		t.Fatalf("unexpected paths: %v", pathsByFileID)
	}

	emptyResult, err := repo.GetPathsByFileIDs(nil)
	if err != nil || len(emptyResult) != 0 {
		t.Fatalf("expected empty result without error, got %v / %v", emptyResult, err)
	}
}
