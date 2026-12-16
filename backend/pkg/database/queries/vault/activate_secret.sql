UPDATE vault_config
SET totp_secret_ciphertext = pending_totp_secret_ciphertext,
    pending_totp_secret_ciphertext = NULL,
    pending_created_at = NULL,
    confirmed_at = $1,
    last_used_step = $2,
    updated_at = now()
WHERE id = 1
  AND pending_totp_secret_ciphertext IS NOT NULL;
