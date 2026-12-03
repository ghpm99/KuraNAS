SELECT
    id,
    type,
    title,
    message,
    metadata,
    is_read,
    created_at,
    group_key,
    group_count,
    is_grouped,
    target_type,
    target_id
FROM notifications
WHERE
    ($1::boolean OR type = $2)
    AND ($3::boolean OR is_read = $4)
    AND created_at >= NOW() - INTERVAL '30 days'
ORDER BY created_at DESC, id DESC
LIMIT $5 OFFSET $6;
