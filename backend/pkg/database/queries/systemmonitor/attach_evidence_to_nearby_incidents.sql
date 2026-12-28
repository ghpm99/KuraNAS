INSERT INTO system_monitor_evidence (incident_id, observed_at, source, description, raw_text)
SELECT incident.id, $1::TIMESTAMPTZ, $2, $3, $4
FROM system_monitor_incident AS incident
WHERE incident.kind <> 'slow_request'
    AND incident.started_at <= $1::TIMESTAMPTZ + make_interval(secs => $5)
    AND COALESCE(incident.ended_at, NOW()) >= $1::TIMESTAMPTZ - make_interval(secs => $5)
ON CONFLICT (incident_id, observed_at, source, description) DO NOTHING;
