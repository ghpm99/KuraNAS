SELECT
    hf.id,
    hf.name,
    hf.path,
    hf.parent_path,
    hf.format,
    hf.type,
    hf.size,
    hf.updated_at,
    hf.created_at,
    hf.physical_path
FROM
    home_file hf
WHERE
    hf.type = 2
    AND hf.deleted_at IS NULL
    AND NOT EXISTS (SELECT 1 FROM disabled_storage_root_prefix disabled_root WHERE hf.path = disabled_root.root_path OR hf.path ^@ disabled_root.descendant_prefix)
ORDER BY
    hf.size DESC,
    hf.id ASC
LIMIT
    $1
OFFSET
    $2;
