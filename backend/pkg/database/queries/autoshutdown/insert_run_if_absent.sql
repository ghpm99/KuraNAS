INSERT INTO auto_shutdown_run (occurrence_day, scheduled_at, outcome, reason_key, issued_at, recorded_at)
VALUES ($1::date, $2, $3, $4, $5, NOW())
ON CONFLICT (occurrence_day) DO NOTHING;
