package search

import (
	"database/sql"
	"slices"
	"testing"
	"time"

	"nas-go/api/pkg/database"
)

func registerStorageRoot(t *testing.T, dbContext *database.DbContext, path string, label string, isEnabled bool) {
	t.Helper()
	err := dbContext.ExecTx(func(tx *sql.Tx) error {
		_, execErr := tx.Exec(`INSERT INTO storage_root (path, label, enabled) VALUES ($1, $2, $3)`, path, label, isEnabled)
		return execErr
	})
	if err != nil {
		t.Fatalf("register storage root %q: %v", path, err)
	}
}

func setStorageRootEnabled(t *testing.T, dbContext *database.DbContext, path string, isEnabled bool) {
	t.Helper()
	err := dbContext.ExecTx(func(tx *sql.Tx) error {
		_, execErr := tx.Exec(`UPDATE storage_root SET enabled = $2 WHERE path = $1`, path, isEnabled)
		return execErr
	})
	if err != nil {
		t.Fatalf("toggle storage root %q: %v", path, err)
	}
}

func seedFileAtPath(t *testing.T, dbContext *database.DbContext, name string, path string, parentPath string) {
	t.Helper()
	err := dbContext.ExecTx(func(tx *sql.Tx) error {
		_, execErr := tx.Exec(`INSERT INTO home_file (name, path, parent_path, format, size, updated_at, created_at, type, checksum)
			VALUES ($1, $2, $3, '.txt', 1, now(), now(), 2, '')`, name, path, parentPath)
		return execErr
	})
	if err != nil {
		t.Fatalf("seed %q: %v", path, err)
	}
}

func TestSearchHidesItemsOfDisabledRootsUntilReenabled_Postgres(t *testing.T) {
	repository, dbContext := newSearchPostgresRepository(t)
	registerStorageRoot(t, dbContext, "/lib", "lib", false)
	registerStorageRoot(t, dbContext, `D:\Midia`, "midia", false)
	seedHomeFile(t, dbContext, searchSeedFile{name: "budget.txt", format: ".txt", fileType: 2, updatedAt: time.Now().UTC()})
	seedFileAtPath(t, dbContext, "budget windows.txt", `D:\Midia\budget windows.txt`, `D:\Midia`)
	seedFileAtPath(t, dbContext, "budget neighbor.txt", "/lib2/budget neighbor.txt", "/lib2")

	results, err := repository.SearchFiles("budget", 10)
	if err != nil {
		t.Fatalf("SearchFiles: %v", err)
	}
	if got := fileNames(results); !slices.Equal(got, []string{"budget neighbor.txt"}) {
		t.Fatalf("with disabled roots names = %v, want only the neighbor outside them", got)
	}

	setStorageRootEnabled(t, dbContext, "/lib", true)
	setStorageRootEnabled(t, dbContext, `D:\Midia`, true)

	results, err = repository.SearchFiles("budget", 10)
	if err != nil {
		t.Fatalf("SearchFiles after re-enable: %v", err)
	}
	if got := len(results); got != 3 {
		t.Fatalf("re-enabled roots must bring every item back, got %v", fileNames(results))
	}
}

func TestSearchTracksAndImagesSkipDisabledRoots_Postgres(t *testing.T) {
	repository, dbContext := newSearchPostgresRepository(t)
	registerStorageRoot(t, dbContext, "/lib", "lib", false)
	now := time.Now().UTC()
	trackID := seedHomeFile(t, dbContext, searchSeedFile{name: "sunrise.mp3", format: ".mp3", fileType: 2, updatedAt: now})
	seedAudioTrackMetadata(t, dbContext, trackID, "Sunrise", "Band", "Morning")
	imageID := seedHomeFile(t, dbContext, searchSeedFile{name: "sunrise.jpg", format: ".jpg", fileType: 2, updatedAt: now})
	seedImageMetadata(t, dbContext, imageID, "sunrise over the sea")

	tracks, err := repository.SearchTracks("sunrise", 10)
	if err != nil {
		t.Fatalf("SearchTracks: %v", err)
	}
	images, err := repository.SearchImages("sunrise", 10)
	if err != nil {
		t.Fatalf("SearchImages: %v", err)
	}
	if len(tracks) != 0 || len(images) != 0 {
		t.Fatalf("disabled root leaked tracks=%v images=%v", trackTitles(tracks), images)
	}
}
