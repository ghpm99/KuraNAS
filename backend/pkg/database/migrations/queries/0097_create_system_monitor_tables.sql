CREATE TABLE IF NOT EXISTS system_monitor_incident (
    id               SERIAL PRIMARY KEY,
    incident_key     TEXT NOT NULL UNIQUE,
    kind             TEXT NOT NULL CHECK (kind IN ('freeze', 'link_down', 'network_isolated', 'disk_error', 'volume_missing', 'slow_request', 'unexpected_shutdown')),
    severity         TEXT NOT NULL CHECK (severity IN ('info', 'warning', 'critical')),
    component        TEXT NOT NULL DEFAULT '',
    started_at       TIMESTAMPTZ NOT NULL,
    ended_at         TIMESTAMPTZ NULL,
    occurrence_count INT NOT NULL DEFAULT 1,
    peak_duration_ms BIGINT NOT NULL DEFAULT 0,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS system_monitor_incident_started_at
    ON system_monitor_incident (started_at DESC, id DESC);

CREATE TABLE IF NOT EXISTS system_monitor_evidence (
    id          SERIAL PRIMARY KEY,
    incident_id INT NOT NULL REFERENCES system_monitor_incident (id) ON DELETE CASCADE,
    observed_at TIMESTAMPTZ NOT NULL,
    source      TEXT NOT NULL,
    description TEXT NOT NULL,
    raw_text    TEXT NOT NULL DEFAULT '',
    UNIQUE (incident_id, observed_at, source, description)
);

CREATE TABLE IF NOT EXISTS system_monitor_state (
    id                    INT PRIMARY KEY CHECK (id = 1),
    monitoring_since      TIMESTAMPTZ NOT NULL,
    last_alive_at         TIMESTAMPTZ NOT NULL,
    is_stopped_cleanly    BOOLEAN NOT NULL,
    last_event_record_id  BIGINT NOT NULL DEFAULT 0
);
