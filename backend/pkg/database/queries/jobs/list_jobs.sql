SELECT
    id,
    type,
    priority,
    scope,
    status,
    created_at,
    started_at,
    ended_at,
    cancel_requested,
    last_error
FROM worker_job
WHERE
    ($1::boolean OR status = $2)
    AND ($3::boolean OR type = $4)
    AND ($5::boolean OR priority = $6)
ORDER BY
    CASE WHEN $9::boolean THEN
        CASE status WHEN 'running' THEN 0 WHEN 'queued' THEN 1 ELSE 2 END
    END ASC,
    CASE WHEN $10::boolean THEN created_at END ASC,
    CASE WHEN NOT $10::boolean THEN created_at END DESC,
    CASE WHEN $10::boolean THEN id END ASC,
    CASE WHEN NOT $10::boolean THEN id END DESC
LIMIT $7 OFFSET $8;
