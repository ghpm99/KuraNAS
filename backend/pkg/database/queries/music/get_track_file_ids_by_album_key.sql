SELECT DISTINCT
    hf.id
FROM
    audio_metadata_effective am
    JOIN home_file hf ON hf.id = am.file_id
WHERE
    am.catalog_album_key = $1
    AND hf.deleted_at IS NULL
    AND NOT EXISTS (SELECT 1 FROM disabled_storage_root_prefix disabled_root WHERE hf.path = disabled_root.root_path OR hf.path ^@ disabled_root.descendant_prefix)
ORDER BY
    hf.id ASC;
