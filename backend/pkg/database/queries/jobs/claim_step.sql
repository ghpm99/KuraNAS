UPDATE worker_step
SET
    status = 'running',
    attempts = $3,
    started_at = $4
WHERE id = $1
  AND status = $2;
