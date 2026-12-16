package video

import (
	"testing"

	"nas-go/api/internal/testutil"
)

func TestPlaylistByIDAndSectionShareTheSameCover_Postgres(t *testing.T) {
	repository := NewRepository(testutil.NewPostgresDB(t, "kuranas_video_it"))
	ids := seedVideoFiles(t, repository, []seededVideoFile{
		{name: "e1.mkv", folder: "/data/Show"},
		{name: "e2.mkv", folder: "/data/Show"},
	})
	playlistID := seedPlaylistWithVideos(t, repository, ids, "e1.mkv", "e2.mkv")

	playlistById, err := repository.GetVideoPlaylistByID(playlistID)
	if err != nil {
		t.Fatalf("by id: %v", err)
	}
	sectionPlaylists, err := repository.GetVideoPlaylistsBySection(PlaylistSectionFilter{Classifications: []string{"series"}}, 10, 0)
	if err != nil || len(sectionPlaylists) != 1 {
		t.Fatalf("section = %d err = %v, want 1", len(sectionPlaylists), err)
	}

	if !playlistById.CoverVideoID.Valid || playlistById.CoverVideoID.Int64 != int64(ids["e1.mkv"]) {
		t.Fatalf("by id cover = %+v, want %d", playlistById.CoverVideoID, ids["e1.mkv"])
	}
	if playlistById.CoverVideoID != sectionPlaylists[0].CoverVideoID {
		t.Fatalf("by id cover %+v differs from section cover %+v", playlistById.CoverVideoID, sectionPlaylists[0].CoverVideoID)
	}
}
