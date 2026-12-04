SELECT
    hf.id,
    hf.name,
    hf.path,
    hf.parent_path,
    hf.format,
    hf.size,
    hf.updated_at,
    hf.created_at,
    hf.last_interaction,
    hf.last_backup,
    hf.type,
    hf.checksum,
    hf.deleted_at,
    hf.starred,
    hf.physical_path
FROM
    home_file hf
WHERE
    hf.deleted_at IS NULL
    AND NOT EXISTS (SELECT 1 FROM disabled_storage_root_prefix disabled_root WHERE hf.path = disabled_root.root_path OR hf.path ^@ disabled_root.descendant_prefix)
    AND hf.starred = TRUE
    AND CASE $1::text
        WHEN 'folders' THEN hf.type = 1
        WHEN 'files' THEN hf.type = 2 AND NOT (lower(hf.format) = ANY ($2::text[]))
        WHEN 'media' THEN hf.type = 2 AND lower(hf.format) = ANY ($2::text[])
        ELSE TRUE
    END
ORDER BY
    hf.starred_at DESC NULLS LAST,
    hf.id DESC
LIMIT
    $3
OFFSET
    $4;
