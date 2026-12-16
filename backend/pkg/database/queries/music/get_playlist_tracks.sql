SELECT
    pt.id,
    pt.playlist_id,
    pt.file_id,
    pt.position,
    pt.added_at,
    hf.id,
    hf."name",
    hf."path",
    hf.parent_path,
    hf.format,
    hf."size",
    hf.updated_at,
    hf.created_at,
    hf.last_interaction,
    hf.last_backup,
    hf."type",
    hf.checksum,
    hf.deleted_at,
    hf.starred,
    COALESCE(am.id, 0),
    COALESCE(am.file_id, 0),
    COALESCE(am.PATH, ''),
    COALESCE(am.mime, ''),
    COALESCE(am.LENGTH, 0),
    COALESCE(am.bitrate, 0),
    COALESCE(am.sample_rate, 0),
    COALESCE(am.channels, 0),
    COALESCE(am.bitrate_mode, 0),
    COALESCE(am.encoder_info, ''),
    COALESCE(am.bit_depth, 0),
    COALESCE(am.title, ''),
    COALESCE(am.artist, ''),
    COALESCE(am.album, ''),
    COALESCE(am.album_artist, ''),
    COALESCE(am.track_number, ''),
    COALESCE(am.genre, ''),
    COALESCE(am.composer, ''),
    COALESCE(am.YEAR, ''),
    COALESCE(am.recording_date, ''),
    COALESCE(am.encoder, ''),
    COALESCE(am.publisher, ''),
    COALESCE(am.original_release_date, ''),
    COALESCE(am.original_artist, ''),
    COALESCE(am.lyricist, ''),
    COALESCE(am.lyrics, ''),
    COALESCE(am.created_at, TIMESTAMPTZ '0001-01-01 00:00:00+00')
FROM
    playlist_track pt
    INNER JOIN home_file hf ON pt.file_id = hf.id
    LEFT JOIN audio_metadata_effective am ON hf.id = am.file_id
WHERE
    pt.playlist_id = $1
    AND hf.deleted_at IS NULL
    AND NOT EXISTS (SELECT 1 FROM disabled_storage_root_prefix disabled_root WHERE hf.path = disabled_root.root_path OR hf.path ^@ disabled_root.descendant_prefix)
ORDER BY
    pt.position,
    pt.id
LIMIT
    $2
OFFSET
    $3;
