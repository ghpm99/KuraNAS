SELECT EXISTS (
    SELECT 1
    FROM system_monitor_incident
    WHERE kind = $1
        AND started_at <= $2::TIMESTAMPTZ + make_interval(secs => $3)
        AND COALESCE(ended_at, NOW()) >= $2::TIMESTAMPTZ - make_interval(secs => $3)
);
