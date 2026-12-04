package video

import (
	"database/sql"
	"slices"
	"testing"

	"nas-go/api/internal/testutil"
)

func setVideoStorageRoot(t *testing.T, repository *Repository, path string, isEnabled bool) {
	t.Helper()
	err := repository.DbContext.ExecTx(func(tx *sql.Tx) error {
		_, execErr := tx.Exec(`INSERT INTO storage_root (path, label, enabled) VALUES ($1, $1, $2)
			ON CONFLICT (path) DO UPDATE SET enabled = EXCLUDED.enabled`, path, isEnabled)
		return execErr
	})
	if err != nil {
		t.Fatalf("set storage root %q: %v", path, err)
	}
}

func libraryVideoNames(t *testing.T, repository *Repository) []string {
	t.Helper()
	page, err := repository.ListLibraryVideos(LibraryVideosRequest{
		Ordering: LibraryVideoOrdering{Sort: LibraryVideoSortName, Direction: SortDirectionAscending},
		Page:     1,
		PageSize: 10,
	})
	if err != nil {
		t.Fatalf("library videos: %v", err)
	}
	return namesOf(page.Items)
}

func TestLibraryHidesVideosOfDisabledRootsUntilReenabled_Postgres(t *testing.T) {
	repository := NewRepository(testutil.NewPostgresDB(t, "kuranas_video_it"))
	seedVideoFiles(t, repository, []seededVideoFile{
		{name: "kept.mkv", folder: "/active/shows"},
		{name: "hidden.mkv", folder: "/paused/shows"},
	})
	setVideoStorageRoot(t, repository, "/active", true)
	setVideoStorageRoot(t, repository, "/paused", false)

	if names := libraryVideoNames(t, repository); !slices.Equal(names, []string{"kept.mkv"}) {
		t.Fatalf("library with disabled root = %v", names)
	}
	recent, err := repository.GetRecentVideos(10)
	if err != nil {
		t.Fatalf("recent videos: %v", err)
	}
	catalog, err := repository.GetCatalogVideos(10)
	if err != nil {
		t.Fatalf("catalog videos: %v", err)
	}
	if !slices.Equal(namesOf(recent), []string{"kept.mkv"}) || !slices.Equal(namesOf(catalog), []string{"kept.mkv"}) {
		t.Fatalf("recent=%v catalog=%v, want only kept.mkv", namesOf(recent), namesOf(catalog))
	}

	setVideoStorageRoot(t, repository, "/paused", true)

	if names := libraryVideoNames(t, repository); !slices.Equal(names, []string{"hidden.mkv", "kept.mkv"}) {
		t.Fatalf("re-enabled root must bring its videos back, got %v", names)
	}
}
