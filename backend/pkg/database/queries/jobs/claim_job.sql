UPDATE worker_job
SET
    status = 'running',
    started_at = $3
WHERE id = $1
  AND status = $2;
