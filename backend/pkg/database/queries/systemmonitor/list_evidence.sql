SELECT observed_at, source, description, raw_text
FROM system_monitor_evidence
WHERE incident_id = $1
ORDER BY observed_at, id;
