UPDATE worker_job
SET
    status = 'canceled',
    ended_at = NOW(),
    cancel_requested = TRUE
WHERE id = $1
  AND status IN ('queued', 'running')
RETURNING id;
