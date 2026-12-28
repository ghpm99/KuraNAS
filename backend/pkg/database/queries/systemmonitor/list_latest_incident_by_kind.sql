SELECT
    kind,
    BOOL_OR(ended_at IS NULL),
    MAX(started_at)
FROM system_monitor_incident
GROUP BY kind;
