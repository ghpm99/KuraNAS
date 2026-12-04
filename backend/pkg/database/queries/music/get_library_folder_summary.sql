SELECT
    COUNT(*) AS track_count,
    COALESCE(ROUND(SUM(am.length)), 0)::BIGINT AS total_length_seconds
FROM
    home_file hf
    LEFT JOIN audio_metadata am ON am.file_id = hf.id
WHERE
    hf.format = ANY ($1)
    AND hf.deleted_at IS NULL
    AND NOT EXISTS (SELECT 1 FROM disabled_storage_root_prefix disabled_root WHERE hf.path = disabled_root.root_path OR hf.path ^@ disabled_root.descendant_prefix)
    AND (
        hf.parent_path = $2
        OR hf.parent_path LIKE $3
    )
HAVING
    COUNT(*) > 0;
