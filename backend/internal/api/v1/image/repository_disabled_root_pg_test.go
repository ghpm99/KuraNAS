package image

import (
	"database/sql"
	"testing"
)

func setImageStorageRoot(t *testing.T, repository *LibraryRepository, path string, isEnabled bool) {
	t.Helper()
	err := repository.Db.ExecTx(func(tx *sql.Tx) error {
		_, execErr := tx.Exec(`INSERT INTO storage_root (path, label, enabled) VALUES ($1, $1, $2)
			ON CONFLICT (path) DO UPDATE SET enabled = EXCLUDED.enabled`, path, isEnabled)
		return execErr
	})
	if err != nil {
		t.Fatalf("set storage root %q: %v", path, err)
	}
}

func TestLibraryHidesImagesOfDisabledRootsUntilReenabled_Postgres(t *testing.T) {
	repository := newLibraryPostgresRepository(t)
	seedLibraryImages(t, repository, []seededImage{
		{name: "kept.jpg", folder: "/active/trip", format: ".jpg", takenAt: utcTime(2022, 1, 1)},
		{name: "hidden.jpg", folder: "/paused/trip", format: ".jpg", takenAt: utcTime(2022, 1, 2)},
	})
	setImageStorageRoot(t, repository, "/active", true)
	setImageStorageRoot(t, repository, "/paused", false)
	query := LibraryListQuery{Sort: LibrarySortTakenAt, Order: LibrarySortOrderDesc, Limit: 10}

	assertNames(t, "listing with disabled root", listNames(t, repository, query), []string{"kept.jpg"})
	total, err := repository.CountLibraryImages(LibraryFilter{})
	if err != nil || total != 1 {
		t.Fatalf("count = %d err %v", total, err)
	}
	folders, err := repository.ListLibraryFolders(LibraryFolderQuery{Scopes: []LibraryFolderScope{{Prefix: "/paused/"}}, Separator: "/", Limit: 10})
	if err != nil || len(folders) != 0 {
		t.Fatalf("folders of a disabled root = %+v err %v", folders, err)
	}

	setImageStorageRoot(t, repository, "/paused", true)

	assertNames(t, "listing after re-enable", listNames(t, repository, query), []string{"hidden.jpg", "kept.jpg"})
}
