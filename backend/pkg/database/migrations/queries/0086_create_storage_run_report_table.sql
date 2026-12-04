CREATE TABLE IF NOT EXISTS storage_run_report (
    job_id INT PRIMARY KEY REFERENCES worker_job (id) ON DELETE CASCADE,
    run_kind VARCHAR(16) NOT NULL,
    outcome VARCHAR(32) NOT NULL,
    started_at TIMESTAMPTZ NOT NULL,
    ended_at TIMESTAMPTZ NOT NULL,
    copied INT NOT NULL DEFAULT 0,
    versioned INT NOT NULL DEFAULT 0,
    purged INT NOT NULL DEFAULT 0,
    demoted INT NOT NULL DEFAULT 0,
    promoted INT NOT NULL DEFAULT 0,
    failures INT NOT NULL DEFAULT 0,
    failed_items JSONB NOT NULL DEFAULT '[]'
);

CREATE INDEX IF NOT EXISTS idx_storage_run_report_kind_ended_at ON storage_run_report (run_kind, ended_at DESC);
