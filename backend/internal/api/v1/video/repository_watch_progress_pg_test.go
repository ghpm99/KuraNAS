package video

import (
	"database/sql"
	"errors"
	"testing"

	"nas-go/api/internal/testutil"
)

func TestVideoWatchProgress_Postgres(t *testing.T) {
	dbContext := testutil.NewPostgresDB(t, "kuranas_video_it")
	repository := NewRepository(dbContext)

	seedErr := dbContext.ExecTx(func(tx *sql.Tx) error {
		if _, err := tx.Exec(`TRUNCATE video_watch_progress, home_file RESTART IDENTITY CASCADE`); err != nil {
			return err
		}
		_, err := tx.Exec(`INSERT INTO home_file (name, path, parent_path, format, size, updated_at, created_at, type, checksum, deleted_at)
			VALUES ('a.mp4', '/v/a.mp4', '/v', '.mp4', 1, now(), now(), 2, '', NULL),
			       ('b.mp4', '/v/b.mp4', '/v', '.mp4', 1, now(), now(), 2, '', NULL)`)
		return err
	})
	if seedErr != nil {
		t.Fatalf("seed: %v", seedErr)
	}

	save := func(progress VideoWatchProgressModel) {
		t.Helper()
		err := dbContext.ExecTx(func(tx *sql.Tx) error {
			_, upsertErr := repository.UpsertVideoWatchProgress(tx, progress)
			return upsertErr
		})
		if err != nil {
			t.Fatalf("upsert: %v", err)
		}
	}

	save(VideoWatchProgressModel{ClientID: "tv", VideoID: 1, PositionSeconds: 10, DurationSeconds: 100})
	save(VideoWatchProgressModel{ClientID: "tv", VideoID: 1, PositionSeconds: 55, DurationSeconds: 100, Completed: true})
	save(VideoWatchProgressModel{ClientID: "tv", VideoID: 2, PositionSeconds: 3, DurationSeconds: 30})
	save(VideoWatchProgressModel{ClientID: "phone", VideoID: 1, PositionSeconds: 99, DurationSeconds: 100})

	overwritten, err := repository.GetVideoWatchProgress("tv", 1)
	if err != nil {
		t.Fatalf("get tv/1: %v", err)
	}
	if overwritten.PositionSeconds != 55 || !overwritten.Completed || overwritten.UpdatedAt.IsZero() {
		t.Fatalf("expected upsert to overwrite the row, got %+v", overwritten)
	}

	otherVideo, err := repository.GetVideoWatchProgress("tv", 2)
	if err != nil || otherVideo.PositionSeconds != 3 || otherVideo.Completed {
		t.Fatalf("expected isolated progress for video 2, got %+v err=%v", otherVideo, err)
	}

	otherClient, err := repository.GetVideoWatchProgress("phone", 1)
	if err != nil || otherClient.PositionSeconds != 99 {
		t.Fatalf("expected isolated progress for other client, got %+v err=%v", otherClient, err)
	}

	if _, err := repository.GetVideoWatchProgress("tv", 99); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected sql.ErrNoRows for missing progress, got %v", err)
	}

	if err := dbContext.ExecTx(func(tx *sql.Tx) error {
		_, deleteErr := tx.Exec(`DELETE FROM home_file WHERE id = 1`)
		return deleteErr
	}); err != nil {
		t.Fatalf("delete file: %v", err)
	}
	if _, err := repository.GetVideoWatchProgress("tv", 1); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected cascade to remove progress, got %v", err)
	}
	if _, err := repository.GetVideoWatchProgress("tv", 2); err != nil {
		t.Fatalf("progress of surviving video must remain: %v", err)
	}
}

func TestGetContinueWatchingVideos_Postgres(t *testing.T) {
	dbContext := testutil.NewPostgresDB(t, "kuranas_video_it")
	repository := NewRepository(dbContext)

	seedErr := dbContext.ExecTx(func(tx *sql.Tx) error {
		if _, err := tx.Exec(`TRUNCATE video_watch_progress, home_file RESTART IDENTITY CASCADE`); err != nil {
			return err
		}
		_, err := tx.Exec(`INSERT INTO home_file (name, path, parent_path, format, size, updated_at, created_at, type, checksum, deleted_at)
			VALUES ('a.mp4', '/v/a.mp4', '/v', '.mp4', 1, now(), now(), 2, '', NULL),
			       ('b.mp4', '/v/b.mp4', '/v', '.mp4', 1, now(), now(), 2, '', NULL),
			       ('c.mp4', '/v/c.mp4', '/v', '.mp4', 1, now(), now(), 2, '', NULL),
			       ('d.mp4', '/v/d.mp4', '/v', '.mp4', 1, now(), now(), 2, '', NULL),
			       ('e.mp4', '/v/e.mp4', '/v', '.mp4', 1, now(), now(), 2, '', now()),
			       ('f.mp4', '/v/f.mp4', '/v', '.mp4', 1, now(), now(), 2, '', NULL)`)
		return err
	})
	if seedErr != nil {
		t.Fatalf("seed: %v", seedErr)
	}

	save := func(progress VideoWatchProgressModel) {
		t.Helper()
		err := dbContext.ExecTx(func(tx *sql.Tx) error {
			_, upsertErr := repository.UpsertVideoWatchProgress(tx, progress)
			return upsertErr
		})
		if err != nil {
			t.Fatalf("upsert: %v", err)
		}
	}

	save(VideoWatchProgressModel{ClientID: "tv", VideoID: 1, PositionSeconds: 10, DurationSeconds: 100})
	save(VideoWatchProgressModel{ClientID: "tv", VideoID: 2, PositionSeconds: 20, DurationSeconds: 100, Completed: true})
	save(VideoWatchProgressModel{ClientID: "tv", VideoID: 3, PositionSeconds: 0, DurationSeconds: 100})
	save(VideoWatchProgressModel{ClientID: "tv", VideoID: 4, PositionSeconds: 30, DurationSeconds: 100})
	save(VideoWatchProgressModel{ClientID: "tv", VideoID: 5, PositionSeconds: 40, DurationSeconds: 100})
	save(VideoWatchProgressModel{ClientID: "phone", VideoID: 6, PositionSeconds: 50, DurationSeconds: 100})
	save(VideoWatchProgressModel{ClientID: "tv", VideoID: 1, PositionSeconds: 15, DurationSeconds: 100})

	items, err := repository.GetContinueWatchingVideos("tv", 10)
	if err != nil {
		t.Fatalf("GetContinueWatchingVideos: %v", err)
	}
	if len(items) != 2 || items[0].ID != 1 || items[1].ID != 4 {
		t.Fatalf("expected videos 1 then 4 (completed, zero position, deleted and other client excluded), got %+v", items)
	}
	if items[0].PositionSeconds != 15 || items[0].DurationSeconds != 100 || items[0].ProgressUpdatedAt.IsZero() || items[0].Name != "a.mp4" {
		t.Fatalf("unexpected first item %+v", items[0])
	}

	if items[0].SeriesName.Valid || items[0].SeriesPlaylistID.Valid || items[0].SeriesSeason.Valid || items[0].SeriesEpisode.Valid {
		t.Fatalf("standalone video must have null series fields, got %+v", items[0])
	}

	seriesErr := dbContext.ExecTx(func(tx *sql.Tx) error {
		if _, err := tx.Exec(`INSERT INTO video_playlist (type, source_path, name, is_auto, classification, is_hidden)
			VALUES ('series', '/v/serie', 'Minha Serie', TRUE, 'series', FALSE)`); err != nil {
			return err
		}
		if _, err := tx.Exec(`INSERT INTO video_playlist_item (playlist_id, video_id, order_index, source_kind, season, episode)
			SELECT id, 4, 0, 'auto', 1, 5 FROM video_playlist WHERE name = 'Minha Serie'`); err != nil {
			return err
		}
		_, err := tx.Exec(`INSERT INTO video_manual_override (file_id, season, episode) VALUES (4, 2, NULL)`)
		return err
	})
	if seriesErr != nil {
		t.Fatalf("seed series: %v", seriesErr)
	}

	withSeries, err := repository.GetContinueWatchingVideos("tv", 10)
	if err != nil || len(withSeries) != 2 {
		t.Fatalf("GetContinueWatchingVideos with series: %+v err=%v", withSeries, err)
	}
	episodeItem := withSeries[1]
	if !episodeItem.SeriesName.Valid || episodeItem.SeriesName.String != "Minha Serie" || !episodeItem.SeriesPlaylistID.Valid ||
		episodeItem.SeriesSeason.Int64 != 2 || episodeItem.SeriesEpisode.Int64 != 5 {
		t.Fatalf("expected series Minha Serie season 2 (override) episode 5, got %+v", episodeItem)
	}

	limited, err := repository.GetContinueWatchingVideos("tv", 1)
	if err != nil || len(limited) != 1 || limited[0].ID != 1 {
		t.Fatalf("expected limit to keep the most recently updated, got %+v err=%v", limited, err)
	}
}

func TestGetVideoWatchProgressByVideos_Postgres(t *testing.T) {
	dbContext := testutil.NewPostgresDB(t, "kuranas_video_it")
	repository := NewRepository(dbContext)

	seedErr := dbContext.ExecTx(func(tx *sql.Tx) error {
		if _, err := tx.Exec(`TRUNCATE video_watch_progress, home_file RESTART IDENTITY CASCADE`); err != nil {
			return err
		}
		_, err := tx.Exec(`INSERT INTO home_file (name, path, parent_path, format, size, updated_at, created_at, type, checksum, deleted_at)
			VALUES ('a.mp4', '/v/a.mp4', '/v', '.mp4', 1, now(), now(), 2, '', NULL),
			       ('b.mp4', '/v/b.mp4', '/v', '.mp4', 1, now(), now(), 2, '', NULL),
			       ('c.mp4', '/v/c.mp4', '/v', '.mp4', 1, now(), now(), 2, '', NULL)`)
		return err
	})
	if seedErr != nil {
		t.Fatalf("seed: %v", seedErr)
	}

	service := NewService(repository)
	if err := service.SetVideoWatched("tv", 1, true); err != nil {
		t.Fatalf("mark watched: %v", err)
	}
	if err := service.SetVideoWatched("tv", 2, true); err != nil {
		t.Fatalf("mark watched: %v", err)
	}
	if err := service.SetVideoWatched("tv", 2, false); err != nil {
		t.Fatalf("mark unwatched: %v", err)
	}
	if err := service.SetVideoWatched("phone", 3, true); err != nil {
		t.Fatalf("mark watched other client: %v", err)
	}
	if err := service.SetVideoWatched("tv", 99, true); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected sql.ErrNoRows for unknown video, got %v", err)
	}

	progressList, err := repository.GetVideoWatchProgressByVideos("tv", []int{1, 2, 3})
	if err != nil || len(progressList) != 2 {
		t.Fatalf("expected two rows for tv, got %+v err=%v", progressList, err)
	}
	progressByVideo := map[int]VideoWatchProgressModel{}
	for _, progress := range progressList {
		progressByVideo[progress.VideoID] = progress
	}
	if !progressByVideo[1].Completed {
		t.Fatalf("video 1 must be completed: %+v", progressByVideo[1])
	}
	if progressByVideo[2].Completed || progressByVideo[2].PositionSeconds != 0 {
		t.Fatalf("video 2 must be unwatched: %+v", progressByVideo[2])
	}
}
