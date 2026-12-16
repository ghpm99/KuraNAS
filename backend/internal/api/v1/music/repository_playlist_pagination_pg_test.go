package music

import (
	"database/sql"
	"reflect"
	"testing"
)

func collectPlaylistIDsOneByOne(t *testing.T, environment *catalogTestEnvironment, totalPages int) []int {
	t.Helper()
	collectedIDs := []int{}
	for page := 1; page <= totalPages; page++ {
		playlists, err := environment.service.Repository.GetPlaylists(page, 1, "")
		if err != nil {
			t.Fatalf("playlists page %d: %v", page, err)
		}
		for _, playlist := range playlists.Items {
			collectedIDs = append(collectedIDs, playlist.ID)
		}
	}
	return collectedIDs
}

func TestGetPlaylistsPagesCoverEveryPlaylistOnceWhenUpdatedAtTies_Postgres(t *testing.T) {
	environment := newCatalogTestEnvironment(t)

	playlistIDs := []int{}
	err := environment.dbContext.ExecTx(func(tx *sql.Tx) error {
		for _, name := range []string{"A", "B", "C", "D"} {
			playlist, err := environment.service.Repository.CreatePlaylist(tx, name, "", false)
			if err != nil {
				return err
			}
			playlistIDs = append(playlistIDs, playlist.ID)
		}
		if _, err := tx.Exec(`UPDATE playlist SET updated_at = $1`, environment.catalogBaseMoment); err != nil {
			return err
		}
		for index := len(playlistIDs) - 1; index >= 0; index-- {
			if _, err := tx.Exec(`UPDATE playlist SET description = description WHERE id = $1`, playlistIDs[index]); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("seed playlists: %v", err)
	}

	expectedIDs := []int{playlistIDs[3], playlistIDs[2], playlistIDs[1], playlistIDs[0]}
	collectedIDs := collectPlaylistIDsOneByOne(t, environment, len(playlistIDs))
	if !reflect.DeepEqual(collectedIDs, expectedIDs) {
		t.Fatalf("paged playlists = %v, want %v", collectedIDs, expectedIDs)
	}
}

func TestGetPlaylistTracksPagesCoverEveryTrackOnceWhenPositionTies_Postgres(t *testing.T) {
	environment := newCatalogTestEnvironment(t)
	playlistID, _ := seedPlaylistWithTracks(t, environment, []string{"a.mp3", "b.mp3", "c.mp3", "d.mp3"})

	playlistTrackIDs := []int{}
	err := environment.dbContext.ExecTx(func(tx *sql.Tx) error {
		if _, err := tx.Exec(`UPDATE playlist_track SET position = 1 WHERE playlist_id = $1`, playlistID); err != nil {
			return err
		}
		rows, err := tx.Query(`SELECT id FROM playlist_track WHERE playlist_id = $1 ORDER BY id`, playlistID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var playlistTrackID int
			if err := rows.Scan(&playlistTrackID); err != nil {
				return err
			}
			playlistTrackIDs = append(playlistTrackIDs, playlistTrackID)
		}
		return rows.Err()
	})
	if err != nil {
		t.Fatalf("tie positions: %v", err)
	}
	err = environment.dbContext.ExecTx(func(tx *sql.Tx) error {
		for index := len(playlistTrackIDs) - 1; index >= 0; index-- {
			if _, err := tx.Exec(`UPDATE playlist_track SET added_at = added_at WHERE id = $1`, playlistTrackIDs[index]); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("rewrite rows: %v", err)
	}

	collectedIDs := []int{}
	for page := 1; page <= len(playlistTrackIDs); page++ {
		tracks, err := environment.service.Repository.GetPlaylistTracks(playlistID, page, 1)
		if err != nil {
			t.Fatalf("tracks page %d: %v", page, err)
		}
		for _, track := range tracks.Items {
			collectedIDs = append(collectedIDs, track.ID)
		}
	}
	if !reflect.DeepEqual(collectedIDs, playlistTrackIDs) {
		t.Fatalf("paged playlist tracks = %v, want %v", collectedIDs, playlistTrackIDs)
	}
}
