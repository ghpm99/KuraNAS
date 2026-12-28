SELECT id, kind, severity, component, started_at, ended_at, occurrence_count, peak_duration_ms
FROM system_monitor_incident
WHERE ($1 = '' OR kind = $1)
    AND ($2 = '' OR severity = $2)
    AND ($3::TIMESTAMPTZ IS NULL OR started_at >= $3)
    AND ($4::TIMESTAMPTZ IS NULL OR started_at < $4)
ORDER BY (ended_at IS NULL) DESC, started_at DESC, id DESC
LIMIT $5 OFFSET $6;
