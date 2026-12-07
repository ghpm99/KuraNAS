SELECT type
FROM worker_job
WHERE status = 'running'
  AND type IN ('backup_run', 'tier_migration')
ORDER BY id
LIMIT 1
