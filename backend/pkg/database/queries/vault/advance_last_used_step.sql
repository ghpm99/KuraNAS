UPDATE vault_config
SET last_used_step = $1,
    updated_at = now()
WHERE id = 1
  AND last_used_step < $1;
