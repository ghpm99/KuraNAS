UPDATE vault_recovery_code
SET used_at = $2
WHERE id = $1
  AND used_at IS NULL;
