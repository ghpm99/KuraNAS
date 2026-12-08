SELECT
    COUNT(*) FILTER (WHERE status = 'queued'),
    COUNT(*) FILTER (WHERE status = 'running')
FROM worker_job
WHERE status IN ('queued', 'running');
