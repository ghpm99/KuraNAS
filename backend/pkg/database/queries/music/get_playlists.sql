SELECT
    p.id,
    p.name,
    p.description,
    p.is_system,
    p.created_at,
    p.updated_at,
    (SELECT COUNT(*) FROM playlist_track pt WHERE pt.playlist_id = p.id) AS track_count,
    p.is_ai_generated,
    p.kind,
    p.rules,
    COALESCE((
        SELECT SUM(am.length)
        FROM playlist_track pt
            INNER JOIN home_file hf ON hf.id = pt.file_id AND hf.deleted_at IS NULL AND NOT EXISTS (SELECT 1 FROM disabled_storage_root_prefix disabled_root WHERE hf.path = disabled_root.root_path OR hf.path ^@ disabled_root.descendant_prefix)
            INNER JOIN audio_metadata_effective am ON am.file_id = hf.id
        WHERE pt.playlist_id = p.id
    ), 0)::float8 AS total_length_seconds
FROM
    playlist p
WHERE
    p.is_system = FALSE
    AND ($3::text = '' OR strpos(LOWER(p.name), LOWER($3::text)) > 0)
ORDER BY
    p.updated_at DESC,
    p.id DESC
LIMIT
    $1
OFFSET
    $2;
