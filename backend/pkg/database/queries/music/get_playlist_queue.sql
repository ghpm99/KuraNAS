SELECT
    hf.id,
    hf."name",
    hf."path",
    hf.format,
    COALESCE(am.title, ''),
    COALESCE(am.artist, ''),
    COALESCE(am.album, ''),
    COALESCE(am.LENGTH, 0)
FROM
    playlist_track pt
    INNER JOIN home_file hf ON pt.file_id = hf.id
    LEFT JOIN audio_metadata_effective am ON hf.id = am.file_id
WHERE
    pt.playlist_id = $1
    AND hf.deleted_at IS NULL
    AND NOT EXISTS (SELECT 1 FROM disabled_storage_root_prefix disabled_root WHERE hf.path = disabled_root.root_path OR hf.path ^@ disabled_root.descendant_prefix)
ORDER BY
    pt.position
LIMIT
    $2;
