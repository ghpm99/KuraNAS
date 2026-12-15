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
    hf.type = 2
    AND hf.deleted_at IS NULL AND NOT EXISTS (SELECT 1 FROM disabled_storage_root_prefix disabled_root WHERE hf.path = disabled_root.root_path OR hf.path ^@ disabled_root.descendant_prefix)
    AND hf.path !~ '[\\/]\.(takeout_uploads|files-uploads|uploads)[\\/]'
    AND hf.path !~ '[\\/](\.takeout-[^\\/]*\.part|\.[^\\/]*\.kuranas-part)$'
ORDER BY
    GREATEST(hf.created_at, hf.updated_at) DESC,
    hf.id DESC
LIMIT
    $1
OFFSET
    $2;
