INSERT INTO system_monitor_incident (incident_key, kind, severity, component, started_at, ended_at, occurrence_count, peak_duration_ms)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
ON CONFLICT (incident_key) DO UPDATE SET
    ended_at = EXCLUDED.ended_at,
    occurrence_count = EXCLUDED.occurrence_count,
    peak_duration_ms = EXCLUDED.peak_duration_ms
RETURNING id;
