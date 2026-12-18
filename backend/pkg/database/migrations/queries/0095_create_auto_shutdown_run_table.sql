CREATE TABLE IF NOT EXISTS auto_shutdown_run (
    occurrence_day      DATE PRIMARY KEY,
    scheduled_at        TIMESTAMPTZ NOT NULL,
    outcome             TEXT NOT NULL CHECK (outcome IN ('postponed', 'cancelled', 'shutdown_issued', 'command_failed', 'not_evaluated')),
    reason_key          TEXT NOT NULL DEFAULT '',
    issued_at           TIMESTAMPTZ NULL,
    failure_notified_at TIMESTAMPTZ NULL,
    recorded_at         TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
