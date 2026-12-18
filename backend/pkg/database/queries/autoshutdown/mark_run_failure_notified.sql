UPDATE auto_shutdown_run
SET failure_notified_at = $2
WHERE occurrence_day = $1::date;
