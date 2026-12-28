INSERT INTO system_monitor_state (id, monitoring_since, last_alive_at, is_stopped_cleanly)
VALUES (1, $1, $1, FALSE)
ON CONFLICT (id) DO UPDATE SET
    last_alive_at = EXCLUDED.last_alive_at,
    is_stopped_cleanly = FALSE;
