INSERT INTO storage_run_report (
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
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12::jsonb)
ON CONFLICT (job_id) DO UPDATE SET
    run_kind = EXCLUDED.run_kind,
    outcome = EXCLUDED.outcome,
    started_at = EXCLUDED.started_at,
    ended_at = EXCLUDED.ended_at,
    copied = EXCLUDED.copied,
    versioned = EXCLUDED.versioned,
    purged = EXCLUDED.purged,
    demoted = EXCLUDED.demoted,
    promoted = EXCLUDED.promoted,
    failures = EXCLUDED.failures,
    failed_items = EXCLUDED.failed_items;
