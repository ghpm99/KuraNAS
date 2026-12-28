UPDATE system_monitor_incident
SET ended_at = GREATEST(started_at, $1::TIMESTAMPTZ)
WHERE ended_at IS NULL;
