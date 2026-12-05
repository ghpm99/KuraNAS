SELECT
    COUNT(*) FILTER (
        WHERE
            type = 'checksum'
    ) AS checksum,
    COUNT(*) FILTER (
        WHERE
            type = 'metadata'
    ) AS metadata,
    COUNT(*) FILTER (
        WHERE
            type = 'thumbnail'
    ) AS thumbnail,
    (
        SELECT
            COUNT(*)
        FROM
            home_file hf
            LEFT JOIN document_text dt ON dt.file_id = hf.id
        WHERE
            hf.deleted_at IS NULL
            AND hf.format = ANY($1)
            AND (
                dt.file_id IS NULL
                OR dt.source_updated_at < hf.updated_at
            )
    ) AS document_text
FROM
    worker_step
WHERE
    status IN ('queued', 'running')
    AND type IN ('checksum', 'metadata', 'thumbnail');
