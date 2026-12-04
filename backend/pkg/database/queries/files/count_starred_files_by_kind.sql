SELECT
    COUNT(*) AS total,
    COUNT(*) FILTER (WHERE hf.type = 1) AS folders,
    COUNT(*) FILTER (WHERE hf.type = 2 AND NOT (lower(hf.format) = ANY ($1::text[]))) AS files,
    COUNT(*) FILTER (WHERE hf.type = 2 AND lower(hf.format) = ANY ($1::text[])) AS media
FROM
    home_file hf
WHERE
    hf.deleted_at IS NULL
    AND NOT EXISTS (SELECT 1 FROM disabled_storage_root_prefix disabled_root WHERE hf.path = disabled_root.root_path OR hf.path ^@ disabled_root.descendant_prefix)
    AND hf.starred = TRUE;
