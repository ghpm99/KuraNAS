INSERT INTO vault_item (content_ciphertext, created_at, updated_at)
VALUES ($1, $2, $2)
RETURNING id, content_ciphertext, created_at, updated_at;
