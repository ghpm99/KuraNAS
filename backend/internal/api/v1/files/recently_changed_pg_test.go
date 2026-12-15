package files

import (
	"database/sql"
	"slices"
	"testing"
)

func backdateFile(t *testing.T, repo *Repository, path string, createdDaysAgo int, updatedDaysAgo int) {
	t.Helper()
	err := repo.GetDbContext().ExecTx(func(tx *sql.Tx) error {
		_, execErr := tx.Exec(
			`UPDATE home_file SET created_at = now() - make_interval(days => $2), updated_at = now() - make_interval(days => $3) WHERE path = $1`,
			path, createdDaysAgo, updatedDaysAgo,
		)
		return execErr
	})
	if err != nil {
		t.Fatalf("backdate %q: %v", path, err)
	}
}

func markDeleted(t *testing.T, repo *Repository, path string) {
	t.Helper()
	err := repo.GetDbContext().ExecTx(func(tx *sql.Tx) error {
		_, execErr := tx.Exec(`UPDATE home_file SET deleted_at = now() WHERE path = $1`, path)
		return execErr
	})
	if err != nil {
		t.Fatalf("delete %q: %v", path, err)
	}
}

func TestPostgres_RecentlyChangedFilesOrdersByNewestChangeAndExcludesNonListable(t *testing.T) {
	repo := seedTwoRoots(t)
	insertSearchRow(t, repo, "old-created-recent-edit.txt", "/active/old-created-recent-edit.txt", "/active", File)
	insertSearchRow(t, repo, "new-created.txt", "/active/new-created.txt", "/active", File)
	insertSearchRow(t, repo, "stale.txt", "/active/stale.txt", "/active", File)
	insertSearchRow(t, repo, "folder", "/active/folder", "/active", Directory)
	insertSearchRow(t, repo, "gone.txt", "/active/gone.txt", "/active", File)
	insertSearchRow(t, repo, "upload.bin", "/active/.files-uploads/upload.bin", "/active/.files-uploads", File)
	backdateFile(t, repo, "/active/kept.txt", 40, 40)
	backdateFile(t, repo, "/paused/hidden.txt", 0, 0)
	backdateFile(t, repo, "/active/old-created-recent-edit.txt", 30, 0)
	backdateFile(t, repo, "/active/new-created.txt", 1, 1)
	backdateFile(t, repo, "/active/stale.txt", 20, 20)
	backdateFile(t, repo, "/active/folder", 0, 0)
	backdateFile(t, repo, "/active/gone.txt", 0, 0)
	backdateFile(t, repo, "/active/.files-uploads/upload.bin", 0, 0)
	markDeleted(t, repo, "/active/gone.txt")

	changed, err := repo.GetRecentlyChangedFiles(1, 50)
	if err != nil {
		t.Fatalf("GetRecentlyChangedFiles: %v", err)
	}
	expectedNames := []string{"old-created-recent-edit.txt", "new-created.txt", "stale.txt", "kept.txt"}
	if !slices.Equal(namesOf(changed.Items), expectedNames) {
		t.Fatalf("expected %v, got %v", expectedNames, namesOf(changed.Items))
	}

	firstPage, err := repo.GetRecentlyChangedFiles(1, 2)
	if err != nil || len(firstPage.Items) != 2 || !firstPage.Pagination.HasNext {
		t.Fatalf("expected first page of 2 with next, got %+v err=%v", firstPage, err)
	}
	lastPage, err := repo.GetRecentlyChangedFiles(2, 2)
	if err != nil || len(lastPage.Items) != 2 || lastPage.Pagination.HasNext {
		t.Fatalf("expected last page of 2 without next, got %+v err=%v", lastPage, err)
	}
}
