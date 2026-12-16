SELECT totp_secret_ciphertext, pending_totp_secret_ciphertext, pending_created_at, confirmed_at, last_used_step
FROM vault_config
WHERE id = 1;
