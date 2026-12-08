SELECT
    file.id,
    file.name,
    file.path,
    file.parent_path,
    file.format,
    file.size,
    file.created_at,
    file.updated_at,
    COALESCE(file.starred, FALSE),
    tech.duration_seconds,
    tech.width,
    tech.height,
    tech.codec_name,
    progress.position_seconds,
    progress.duration_seconds,
    progress.updated_at,
    series.playlist_id,
    series.series_name,
    series.season,
    series.episode
FROM video_watch_progress progress
JOIN home_file file ON file.id = progress.video_id
LEFT JOIN LATERAL (
    SELECT
        CASE
            WHEN vm.duration ~ '^[0-9]+(\.[0-9]+)?$' THEN vm.duration::double precision
        END AS duration_seconds,
        vm.width,
        vm.height,
        vm.codec_name
    FROM
        video_metadata vm
    WHERE
        vm.id = (
            SELECT
                MAX(latest.id)
            FROM
                video_metadata latest
            WHERE
                latest.file_id = file.id
        )
) tech ON TRUE
LEFT JOIN video_manual_override manual_override ON manual_override.file_id = file.id
LEFT JOIN LATERAL (
    SELECT
        playlist.id AS playlist_id,
        playlist.name AS series_name,
        COALESCE(manual_override.season, playlist_item.season) AS season,
        COALESCE(manual_override.episode, playlist_item.episode) AS episode
    FROM video_playlist_item playlist_item
    JOIN video_playlist playlist ON playlist.id = playlist_item.playlist_id
    WHERE playlist_item.video_id = file.id
      AND playlist.type = 'series'
      AND playlist.is_hidden = FALSE
    ORDER BY playlist.is_auto DESC, playlist.id DESC
    LIMIT 1
) series ON TRUE
WHERE progress.client_id = $1
  AND progress.completed = FALSE
  AND progress.position_seconds > 0
  AND file.deleted_at IS NULL
  AND NOT EXISTS (SELECT 1 FROM disabled_storage_root_prefix disabled_root WHERE file.path = disabled_root.root_path OR file.path ^@ disabled_root.descendant_prefix)
ORDER BY progress.updated_at DESC, file.id DESC
LIMIT $2;
