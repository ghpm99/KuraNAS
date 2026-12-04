package files

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"nas-go/api/internal/testutil"
)

func activePaths(t *testing.T, repo *Repository) []string {
	t.Helper()
	rows, err := repo.GetDbContext().GetDatabase().Query("SELECT path FROM home_file WHERE deleted_at IS NULL ORDER BY path")
	if err != nil {
		t.Fatalf("list active paths: %v", err)
	}
	defer rows.Close()
	paths := []string{}
	for rows.Next() {
		var path string
		if err := rows.Scan(&path); err != nil {
			t.Fatalf("scan path: %v", err)
		}
		paths = append(paths, path)
	}
	return paths
}

func TestPostgres_RemoveSubtreeFromIndexSoftDeletesTheRootTreeAndKeepsDiskFiles(t *testing.T) {
	repo := NewRepository(testutil.NewPostgresDB(t, "kuranas_files_it"))
	truncateHomeFile(t, repo)
	service := &Service{Repository: repo}
	removedRoot := filepath.Join(t.TempDir(), "midia")
	neighborRoot := removedRoot + "2"
	songOnDisk := filepath.Join(removedRoot, "song.flac")
	if err := os.MkdirAll(removedRoot, 0o755); err != nil {
		t.Fatalf("create removed root: %v", err)
	}
	if err := os.WriteFile(songOnDisk, []byte("audio"), 0o644); err != nil {
		t.Fatalf("write song: %v", err)
	}
	insertSearchRow(t, repo, "midia", removedRoot, filepath.Dir(removedRoot), Directory)
	insertSearchRow(t, repo, "song.flac", songOnDisk, removedRoot, File)
	insertSearchRow(t, repo, "midia2", neighborRoot, filepath.Dir(neighborRoot), Directory)
	insertSearchRow(t, repo, "keep.txt", filepath.Join(neighborRoot, "keep.txt"), neighborRoot, File)

	if err := service.RemoveSubtreeFromIndex(removedRoot); err != nil {
		t.Fatalf("RemoveSubtreeFromIndex: %v", err)
	}

	expectedActive := []string{neighborRoot, filepath.Join(neighborRoot, "keep.txt")}
	if !slices.Equal(activePaths(t, repo), expectedActive) {
		t.Fatalf("active=%v, want %v", activePaths(t, repo), expectedActive)
	}
	if _, err := os.Stat(songOnDisk); err != nil {
		t.Fatalf("removing a root from the index must keep its files on disk: %v", err)
	}
}
