SELECT id, kind, severity, component, started_at, ended_at, occurrence_count, peak_duration_ms
FROM system_monitor_incident
WHERE id = $1;
