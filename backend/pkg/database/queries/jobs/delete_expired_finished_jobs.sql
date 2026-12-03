DELETE FROM worker_job
WHERE status IN ('completed', 'failed', 'canceled', 'partial_fail')
  AND COALESCE(ended_at, created_at) < NOW() - INTERVAL '30 days';
