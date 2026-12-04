
WHERE
    hf.deleted_at IS NULL
    AND NOT EXISTS (SELECT 1 FROM disabled_storage_root_prefix disabled_root WHERE hf.path = disabled_root.root_path OR hf.path ^@ disabled_root.descendant_prefix)
    AND hf.format = ANY($1)
    AND NOT EXISTS (
        SELECT 1 FROM image_metadata newer
        WHERE newer.file_id = im.file_id AND newer.id > im.id
    )
