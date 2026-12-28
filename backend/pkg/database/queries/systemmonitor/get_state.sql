SELECT monitoring_since, last_alive_at, is_stopped_cleanly, last_event_record_id
FROM system_monitor_state
WHERE id = 1;
