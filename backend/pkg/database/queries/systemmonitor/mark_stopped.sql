UPDATE system_monitor_state
SET last_alive_at = $1, is_stopped_cleanly = TRUE
WHERE id = 1;
