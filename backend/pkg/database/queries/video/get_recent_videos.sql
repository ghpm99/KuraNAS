SELECT
    id,
    name,
    path,
    parent_path,
    format,
    size,
    created_at,
    updated_at,
    COALESCE(starred, FALSE)
FROM home_file
WHERE deleted_at IS NULL AND NOT EXISTS (SELECT 1 FROM disabled_storage_root_prefix disabled_root WHERE home_file.path = disabled_root.root_path OR home_file.path ^@ disabled_root.descendant_prefix)
  AND format = ANY($1)
ORDER BY created_at DESC, id DESC
LIMIT $2;
