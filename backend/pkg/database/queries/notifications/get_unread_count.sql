SELECT COUNT(*)
FROM notifications
WHERE is_read = FALSE
    AND created_at >= NOW() - INTERVAL '30 days';
