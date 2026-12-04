SELECT
    job_id,
    run_kind,
    outcome,
    started_at,
    ended_at,
    copied,
    versioned,
    purged,
    demoted,
    promoted,
    failures,
    failed_items
FROM
    storage_run_report
WHERE
    run_kind = $1
ORDER BY
    ended_at DESC
LIMIT 1;
