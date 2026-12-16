SELECT id, content_ciphertext, created_at, updated_at
FROM vault_item
WHERE id = $1;
