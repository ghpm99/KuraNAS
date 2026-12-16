SELECT id, salt, code_hash
FROM vault_recovery_code
WHERE used_at IS NULL
ORDER BY id;
