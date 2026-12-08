-- MACHINE_SHUTDOWN marks the host powering off (as opposed to SHUTDOWN, which
-- fires on any process stop). Recreate the check constraint so the INSERT is
-- accepted, otherwise the event would be silently rejected.
ALTER TABLE system_event_log
    DROP CONSTRAINT IF EXISTS system_event_log_event_type_check;

ALTER TABLE system_event_log
    ADD CONSTRAINT system_event_log_event_type_check
    CHECK (event_type IN (
        'STARTUP',
        'SHUTDOWN',
        'WORKER_POOL_STARTED',
        'SCAN_COMPLETED',
        'JOB_FAILED',
        'AI_PROVIDER_UNAVAILABLE',
        'OLLAMA_DAEMON_STARTED',
        'OLLAMA_DAEMON_UNREACHABLE',
        'MACHINE_SHUTDOWN'
    ));
