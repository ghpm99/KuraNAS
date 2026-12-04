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
    home_file hf
    LEFT JOIN audio_metadata_effective am ON am.file_id = hf.id
WHERE
    hf.format = ANY ($1)
    AND hf.deleted_at IS NULL
    AND NOT EXISTS (SELECT 1 FROM disabled_storage_root_prefix disabled_root WHERE hf.path = disabled_root.root_path OR hf.path ^@ disabled_root.descendant_prefix)
    AND (
        hf.parent_path = $2
        OR hf.parent_path LIKE $3
    )
ORDER BY
    hf.parent_path COLLATE "C" ASC,
    COALESCE(am.disc_number, 1) ASC,
    am.track_no ASC NULLS LAST,
    hf."name" COLLATE "C" ASC,
    hf.id ASC
LIMIT
    $4;
