UPDATE notifications
SET group_count = $1, is_read = FALSE, created_at = NOW()
WHERE id = $2;
