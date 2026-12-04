SELECT DISTINCT
    hf.id
FROM
    audio_metadata_effective am
    JOIN home_file hf ON hf.id = am.file_id
WHERE
    hf.deleted_at IS NULL
    AND NOT EXISTS (SELECT 1 FROM disabled_storage_root_prefix disabled_root WHERE hf.path = disabled_root.root_path OR hf.path ^@ disabled_root.descendant_prefix)
    AND (
        hf.parent_path = $1
        OR hf.parent_path LIKE $2
    )
ORDER BY
    hf.id ASC;
