SELECT
    hf.id
FROM
    home_file hf
WHERE
    hf.format = ANY ($1)
    AND hf.deleted_at IS NULL
    AND NOT EXISTS (SELECT 1 FROM disabled_storage_root_prefix disabled_root WHERE hf.path = disabled_root.root_path OR hf.path ^@ disabled_root.descendant_prefix)
    AND hf.starred = TRUE
ORDER BY
    COALESCE(hf.updated_at, hf.created_at) DESC,
    hf.id DESC
LIMIT
    $2;
