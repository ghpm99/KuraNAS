UPDATE notifications
SET is_read = FALSE
WHERE id = $1;
