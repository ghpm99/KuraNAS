INSERT INTO system_monitor_evidence (incident_id, observed_at, source, description, raw_text)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (incident_id, observed_at, source, description) DO NOTHING;
