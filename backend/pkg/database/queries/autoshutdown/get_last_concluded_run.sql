SELECT to_char(occurrence_day, 'YYYY-MM-DD'), scheduled_at, outcome, reason_key, issued_at, failure_notified_at
FROM auto_shutdown_run
WHERE scheduled_at <= $1
ORDER BY scheduled_at DESC
LIMIT 1;
