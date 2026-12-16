UPDATE vault_config
SET pending_totp_secret_ciphertext = $1,
    pending_created_at = $2,
    updated_at = now()
WHERE id = 1;
