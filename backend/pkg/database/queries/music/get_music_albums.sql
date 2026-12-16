SELECT
    am.album,
    am.artist,
    am.YEAR,
    COUNT(*) AS track_count
FROM
    home_file hf
    INNER JOIN audio_metadata_effective am ON hf.id = am.file_id
WHERE
    hf.format = ANY ($1)
    AND hf.deleted_at IS NULL
    AND NOT EXISTS (SELECT 1 FROM disabled_storage_root_prefix disabled_root WHERE hf.path = disabled_root.root_path OR hf.path ^@ disabled_root.descendant_prefix)
    AND am.album != ''
GROUP BY
    am.album,
    am.artist,
    am.YEAR
ORDER BY
    am.album,
    am.artist,
    am.YEAR
LIMIT
    $2
OFFSET
    $3;
