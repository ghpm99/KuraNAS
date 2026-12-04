package analytics

import (
	"database/sql"
	"testing"
)

func seedActiveAndPausedRoots(t *testing.T, repo *Repository) {
	t.Helper()
	err := repo.DbContext.ExecTx(func(tx *sql.Tx) error {
		if _, execErr := tx.Exec(`INSERT INTO storage_root (path, label, enabled) VALUES ('/active', 'active', TRUE), ('/paused', 'paused', FALSE)`); execErr != nil {
			return execErr
		}
		_, execErr := tx.Exec(`INSERT INTO home_file (name, path, parent_path, format, size, updated_at, created_at, type, checksum) VALUES
			('kept.jpg', '/active/kept.jpg', '/active', '.jpg', 100, NOW(), NOW(), 2, 'same'),
			('hidden.jpg', '/paused/hidden.jpg', '/paused', '.png', 1000, NOW(), NOW(), 2, 'same')`)
		return execErr
	})
	if err != nil {
		t.Fatalf("seed roots: %v", err)
	}
}

func TestPostgres_AnalyticsSkipsItemsOfDisabledRoots(t *testing.T) {
	repo := newDuplicateGroupsRepository(t)
	seedActiveAndPausedRoots(t, repo)

	types, err := repo.GetTypeDistribution()
	if err != nil {
		t.Fatalf("type distribution: %v", err)
	}
	var countedFiles, countedBytes int64
	for _, typeShare := range types {
		countedFiles += typeShare.Count
		countedBytes += typeShare.Bytes
	}
	if countedFiles != 1 || countedBytes != 100 {
		t.Fatalf("type distribution counted %d files and %d bytes, want 1 and 100", countedFiles, countedBytes)
	}

	extensions, err := repo.GetExtensionDistribution(10)
	if err != nil {
		t.Fatalf("extension distribution: %v", err)
	}
	if len(extensions) != 1 {
		t.Fatalf("extensions = %+v, want only the active root's", extensions)
	}

	recent, err := repo.GetRecentFiles(10)
	if err != nil {
		t.Fatalf("recent files: %v", err)
	}
	if len(recent) != 1 || recent[0].Name != "kept.jpg" {
		t.Fatalf("recent = %+v, want only kept.jpg", recent)
	}
}
