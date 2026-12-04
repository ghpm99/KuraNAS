SELECT
    CASE
        WHEN dt.file_id IS NULL OR dt.source_updated_at < hf.updated_at THEN ''
        ELSE COALESCE(dt.extracted_text, '')
    END AS extracted_text,
    COALESCE(dt.state = 'partial' AND dt.source_updated_at >= hf.updated_at, FALSE) AS is_partial
FROM
    home_file hf
    LEFT JOIN document_text dt ON dt.file_id = hf.id
WHERE
    hf.id = $1
    AND hf.deleted_at IS NULL
    AND NOT EXISTS (SELECT 1 FROM disabled_storage_root_prefix disabled_root WHERE hf.path = disabled_root.root_path OR hf.path ^@ disabled_root.descendant_prefix)
    AND hf.format = ANY($2);
