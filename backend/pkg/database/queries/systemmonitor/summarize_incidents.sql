SELECT
    kind,
    COUNT(*),
    COALESCE(SUM(EXTRACT(EPOCH FROM COALESCE(ended_at, NOW()) - started_at) * 1000), 0)::BIGINT
FROM system_monitor_incident
WHERE ($1::TIMESTAMPTZ IS NULL OR started_at >= $1)
    AND ($2::TIMESTAMPTZ IS NULL OR started_at < $2)
GROUP BY kind
ORDER BY COUNT(*) DESC, kind;
