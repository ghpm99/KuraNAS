SELECT
    im.taken_at,
    im.file_id
FROM
    image_metadata im
    JOIN home_file hf ON hf.id = im.file_id
WHERE
    hf.deleted_at IS NULL
    AND NOT EXISTS (SELECT 1 FROM disabled_storage_root_prefix disabled_root WHERE hf.path = disabled_root.root_path OR hf.path ^@ disabled_root.descendant_prefix)
    AND hf.format = ANY($1)
    AND im.file_id = $2
ORDER BY
    im.id DESC
LIMIT
    1
