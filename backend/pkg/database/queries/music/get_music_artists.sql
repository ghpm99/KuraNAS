SELECT
    am.artist,
    COUNT(*) AS track_count,
    COUNT(DISTINCT am.album) AS album_count
FROM
    home_file hf
    INNER JOIN audio_metadata_effective am ON hf.id = am.file_id
WHERE
    hf.format = ANY ($1)
    AND hf.deleted_at IS NULL
    AND NOT EXISTS (SELECT 1 FROM disabled_storage_root_prefix disabled_root WHERE hf.path = disabled_root.root_path OR hf.path ^@ disabled_root.descendant_prefix)
    AND am.artist != ''
GROUP BY
    am.artist
ORDER BY
    am.artist
LIMIT
    $2
OFFSET
    $3;
