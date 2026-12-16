UPDATE vault_item
SET content_ciphertext = $2,
    updated_at = $3
WHERE id = $1
RETURNING id, content_ciphertext, created_at, updated_at;
