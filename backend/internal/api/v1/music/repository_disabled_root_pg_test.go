package music

import (
	"database/sql"
	"testing"
)

func (environment *catalogTestEnvironment) setStorageRoot(t *testing.T, path string, isEnabled bool) {
	t.Helper()
	err := environment.dbContext.ExecTx(func(tx *sql.Tx) error {
		_, execErr := tx.Exec(`INSERT INTO storage_root (path, label, enabled) VALUES ($1, $1, $2)
			ON CONFLICT (path) DO UPDATE SET enabled = EXCLUDED.enabled`, path, isEnabled)
		return execErr
	})
	if err != nil {
		t.Fatalf("set storage root %q: %v", path, err)
	}
}

func (environment *catalogTestEnvironment) libraryTrackNames(t *testing.T) []string {
	t.Helper()
	tracks, err := environment.service.GetLibraryTracks(1, 50)
	if err != nil {
		t.Fatalf("library tracks: %v", err)
	}
	names := make([]string, 0, len(tracks.Items))
	for _, track := range tracks.Items {
		names = append(names, track.Name)
	}
	return names
}

func TestLibraryHidesTracksOfDisabledRootsUntilReenabled_Postgres(t *testing.T) {
	environment := newCatalogTestEnvironment(t)
	environment.seedTracks(t, []catalogTrackFixture{
		{name: "kept.mp3", parentPath: "/active/band", updatedAt: environment.catalogBaseMoment,
			metadata: &AudioMetadataModel{Title: "Kept", Artist: "Band", Album: "Live", Length: 100}},
		{name: "hidden.mp3", parentPath: "/paused/band", updatedAt: environment.catalogBaseMoment,
			metadata: &AudioMetadataModel{Title: "Hidden", Artist: "Band", Album: "Live", Length: 50}},
	})
	environment.setStorageRoot(t, "/active", true)
	environment.setStorageRoot(t, "/paused", false)

	if names := environment.libraryTrackNames(t); len(names) != 1 || names[0] != "kept.mp3" {
		t.Fatalf("library tracks with disabled root = %v", names)
	}
	summary, err := environment.service.GetLibraryArtistSummary("band")
	if err != nil {
		t.Fatalf("artist summary: %v", err)
	}
	if summary.TrackCount != 1 || summary.TotalLengthSeconds != 100 {
		t.Fatalf("artist summary with disabled root = %+v", summary)
	}

	environment.setStorageRoot(t, "/paused", true)

	if names := environment.libraryTrackNames(t); len(names) != 2 {
		t.Fatalf("re-enabled root must bring its tracks back, got %v", names)
	}
}
