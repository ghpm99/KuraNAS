DO $$
DECLARE
    duplicate_pair RECORD;
BEGIN
    FOR duplicate_pair IN
        SELECT ranked.id AS discarded_id, ranked.kept_id
        FROM (
            SELECT
                id,
                first_value(id) OVER (
                    PARTITION BY path
                    ORDER BY COALESCE(starred, false) DESC,
                        (checksum IS NOT NULL AND checksum <> '') DESC,
                        id ASC
                ) AS kept_id
            FROM home_file
            WHERE deleted_at IS NULL
        ) ranked
        WHERE ranked.id <> ranked.kept_id
    LOOP
        UPDATE audio_metadata SET file_id = duplicate_pair.kept_id
        WHERE file_id = duplicate_pair.discarded_id
          AND NOT EXISTS (SELECT 1 FROM audio_metadata kept WHERE kept.file_id = duplicate_pair.kept_id AND kept.path = audio_metadata.path);

        UPDATE image_metadata SET file_id = duplicate_pair.kept_id
        WHERE file_id = duplicate_pair.discarded_id
          AND NOT EXISTS (SELECT 1 FROM image_metadata kept WHERE kept.file_id = duplicate_pair.kept_id AND kept.path = image_metadata.path);

        UPDATE video_metadata SET file_id = duplicate_pair.kept_id
        WHERE file_id = duplicate_pair.discarded_id
          AND NOT EXISTS (SELECT 1 FROM video_metadata kept WHERE kept.file_id = duplicate_pair.kept_id AND kept.path = video_metadata.path);

        UPDATE audio_metadata_override SET file_id = duplicate_pair.kept_id
        WHERE file_id = duplicate_pair.discarded_id
          AND NOT EXISTS (SELECT 1 FROM audio_metadata_override kept WHERE kept.file_id = duplicate_pair.kept_id);

        UPDATE video_manual_override SET file_id = duplicate_pair.kept_id
        WHERE file_id = duplicate_pair.discarded_id
          AND NOT EXISTS (SELECT 1 FROM video_manual_override kept WHERE kept.file_id = duplicate_pair.kept_id);

        UPDATE document_text SET file_id = duplicate_pair.kept_id
        WHERE file_id = duplicate_pair.discarded_id
          AND NOT EXISTS (SELECT 1 FROM document_text kept WHERE kept.file_id = duplicate_pair.kept_id);

        UPDATE image_album_item SET file_id = duplicate_pair.kept_id
        WHERE file_id = duplicate_pair.discarded_id
          AND NOT EXISTS (SELECT 1 FROM image_album_item kept WHERE kept.file_id = duplicate_pair.kept_id AND kept.album_id = image_album_item.album_id);

        UPDATE playlist_track SET file_id = duplicate_pair.kept_id
        WHERE file_id = duplicate_pair.discarded_id
          AND NOT EXISTS (SELECT 1 FROM playlist_track kept WHERE kept.file_id = duplicate_pair.kept_id AND kept.playlist_id = playlist_track.playlist_id);

        UPDATE playlist_rule_exclusion SET file_id = duplicate_pair.kept_id
        WHERE file_id = duplicate_pair.discarded_id
          AND NOT EXISTS (SELECT 1 FROM playlist_rule_exclusion kept WHERE kept.file_id = duplicate_pair.kept_id AND kept.playlist_id = playlist_rule_exclusion.playlist_id);

        UPDATE recent_file SET file_id = duplicate_pair.kept_id
        WHERE file_id = duplicate_pair.discarded_id
          AND NOT EXISTS (SELECT 1 FROM recent_file kept WHERE kept.file_id = duplicate_pair.kept_id AND kept.ip_address = recent_file.ip_address);

        UPDATE video_playlist_item SET video_id = duplicate_pair.kept_id
        WHERE video_id = duplicate_pair.discarded_id
          AND NOT EXISTS (SELECT 1 FROM video_playlist_item kept WHERE kept.video_id = duplicate_pair.kept_id AND kept.playlist_id = video_playlist_item.playlist_id);

        UPDATE video_playlist_exclusion SET video_id = duplicate_pair.kept_id
        WHERE video_id = duplicate_pair.discarded_id
          AND NOT EXISTS (SELECT 1 FROM video_playlist_exclusion kept WHERE kept.video_id = duplicate_pair.kept_id AND kept.playlist_id = video_playlist_exclusion.playlist_id);

        UPDATE video_watch_progress SET video_id = duplicate_pair.kept_id
        WHERE video_id = duplicate_pair.discarded_id
          AND NOT EXISTS (SELECT 1 FROM video_watch_progress kept WHERE kept.video_id = duplicate_pair.kept_id AND kept.client_id = video_watch_progress.client_id);

        UPDATE music_play_event SET file_id = duplicate_pair.kept_id WHERE file_id = duplicate_pair.discarded_id;
        UPDATE player_queue SET file_id = duplicate_pair.kept_id WHERE file_id = duplicate_pair.discarded_id;
        UPDATE player_state SET current_file_id = duplicate_pair.kept_id WHERE current_file_id = duplicate_pair.discarded_id;
        UPDATE captures SET file_id = duplicate_pair.kept_id WHERE file_id = duplicate_pair.discarded_id;
        UPDATE video_behavior_event SET video_id = duplicate_pair.kept_id WHERE video_id = duplicate_pair.discarded_id;
        UPDATE video_playback_state SET video_id = duplicate_pair.kept_id WHERE video_id = duplicate_pair.discarded_id;

        UPDATE home_file SET deleted_at = now() WHERE id = duplicate_pair.discarded_id;
    END LOOP;
END
$$;

CREATE UNIQUE INDEX IF NOT EXISTS home_file_active_path_unique ON home_file (path) WHERE deleted_at IS NULL;
