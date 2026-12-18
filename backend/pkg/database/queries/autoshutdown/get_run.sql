SELECT to_char(occurrence_day, 'YYYY-MM-DD'), scheduled_at, outcome, reason_key, issued_at, failure_notified_at
FROM auto_shutdown_run
WHERE occurrence_day = $1::date;
