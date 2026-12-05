WITH full_scan_job AS (
    SELECT
        id,
        status,
        ended_at
    FROM
        worker_job
    WHERE
        (
            type IN ('startup_scan', 'fs_event')
            AND COALESCE(scope ->> 'root', '') <> ''
        )
        OR (
            type = 'reindex_folder'
            AND scope ->> 'reindex_key' = 'all'
        )
)
SELECT
    (
        SELECT
            MIN(id)
        FROM
            full_scan_job
        WHERE
            status IN ('queued', 'running')
    ) AS active_job_id,
    last_finished.ended_at AS last_finished_at,
    last_finished.status AS last_finished_status
FROM
    (
        SELECT
            1
    ) AS single_row
    LEFT JOIN LATERAL (
        SELECT
            status,
            ended_at
        FROM
            full_scan_job
        WHERE
            status IN ('completed', 'partial_fail', 'failed')
            AND ended_at IS NOT NULL
        ORDER BY
            ended_at DESC,
            id DESC
        LIMIT
            1
    ) AS last_finished ON TRUE;
