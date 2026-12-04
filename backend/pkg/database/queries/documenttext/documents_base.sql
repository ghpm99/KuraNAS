FROM
    home_file hf
    LEFT JOIN document_text dt ON dt.file_id = hf.id
WHERE
    hf.type = 2
    AND hf.deleted_at IS NULL
    AND NOT EXISTS (SELECT 1 FROM disabled_storage_root_prefix disabled_root WHERE hf.path = disabled_root.root_path OR hf.path ^@ disabled_root.descendant_prefix)
    AND hf.format = ANY(@1)
