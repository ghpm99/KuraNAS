package files

import (
	"database/sql"
	"slices"
	"testing"

	"nas-go/api/internal/testutil"
)

func setStorageRoot(t *testing.T, repo *Repository, path string, isEnabled bool) {
	t.Helper()
	err := repo.GetDbContext().ExecTx(func(tx *sql.Tx) error {
		_, execErr := tx.Exec(`INSERT INTO storage_root (path, label, enabled) VALUES ($1, $1, $2)
			ON CONFLICT (path) DO UPDATE SET enabled = EXCLUDED.enabled`, path, isEnabled)
		return execErr
	})
	if err != nil {
		t.Fatalf("set storage root %q: %v", path, err)
	}
}

func markStarredAndRecent(t *testing.T, repo *Repository, path string) {
	t.Helper()
	err := repo.GetDbContext().ExecTx(func(tx *sql.Tx) error {
		if _, execErr := tx.Exec(`UPDATE home_file SET starred = TRUE, starred_at = now() WHERE path = $1`, path); execErr != nil {
			return execErr
		}
		_, execErr := tx.Exec(`INSERT INTO recent_file (ip_address, file_id) SELECT '10.0.0.1', id FROM home_file WHERE path = $1`, path)
		return execErr
	})
	if err != nil {
		t.Fatalf("star and access %q: %v", path, err)
	}
}

func seedTwoRoots(t *testing.T) *Repository {
	t.Helper()
	repo := NewRepository(testutil.NewPostgresDB(t, "kuranas_files_it"))
	truncateHomeFile(t, repo)
	setStorageRoot(t, repo, "/active", true)
	setStorageRoot(t, repo, "/paused", false)
	insertSearchRow(t, repo, "kept.txt", "/active/kept.txt", "/active", File)
	insertSearchRow(t, repo, "hidden.txt", "/paused/hidden.txt", "/paused", File)
	markStarredAndRecent(t, repo, "/active/kept.txt")
	markStarredAndRecent(t, repo, "/paused/hidden.txt")
	return repo
}

func TestPostgres_DisabledRootItemsLeaveFilesListingsAndComeBackWhenReenabled(t *testing.T) {
	repo := seedTwoRoots(t)

	children, err := repo.GetActiveChildrenByParentPath("/paused", AllCategory, DefaultChildrenSort, 1, 50)
	if err != nil {
		t.Fatalf("children: %v", err)
	}
	starred, err := repo.GetStarredFiles(1, 50, DefaultStarredListing)
	if err != nil {
		t.Fatalf("starred: %v", err)
	}
	recent, err := repo.GetRecentlyAccessedFiles(1, 50)
	if err != nil {
		t.Fatalf("recent: %v", err)
	}
	counts, err := repo.CountStarredFilesByKind()
	if err != nil {
		t.Fatalf("starred counts: %v", err)
	}
	searched, err := searchNames(t, repo, FileSearchQuery{Query: "txt"})
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if len(children.Items) != 0 {
		t.Fatalf("children of a disabled root leaked: %v", namesOf(children.Items))
	}
	for label, names := range map[string][]string{
		"starred": namesOf(starred.Items),
		"recent":  namesOf(recent.Items),
		"search":  namesOf(searched.Items),
	} {
		if !slices.Equal(names, []string{"kept.txt"}) {
			t.Fatalf("%s = %v, want only kept.txt", label, names)
		}
	}
	if counts.Total != 1 {
		t.Fatalf("starred total = %d, want 1", counts.Total)
	}

	setStorageRoot(t, repo, "/paused", true)

	starred, err = repo.GetStarredFiles(1, 50, DefaultStarredListing)
	if err != nil {
		t.Fatalf("starred after re-enable: %v", err)
	}
	if len(starred.Items) != 2 {
		t.Fatalf("re-enabled root must bring its starred item back, got %v", namesOf(starred.Items))
	}
}
