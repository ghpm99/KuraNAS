SELECT id
FROM worker_job
WHERE status IN ('queued', 'running')
  AND type = $1
  AND scope::jsonb = $2::jsonb
ORDER BY id
LIMIT 1;
