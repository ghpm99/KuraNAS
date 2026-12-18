INSERT INTO auto_shutdown_run (occurrence_day, scheduled_at, outcome, reason_key, issued_at, recorded_at)
VALUES ($1::date, $2, $3, $4, $5, NOW())
ON CONFLICT (occurrence_day) DO UPDATE
    SET scheduled_at = EXCLUDED.scheduled_at,
        outcome      = EXCLUDED.outcome,
        reason_key   = EXCLUDED.reason_key,
        issued_at    = EXCLUDED.issued_at,
        recorded_at  = NOW();
