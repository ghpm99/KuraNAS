INSERT INTO notifications (
    type,
    title,
    message,
    metadata,
    is_read,
    group_key,
    group_count,
    is_grouped,
    target_type,
    target_id
) VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    $6,
    $7,
    $8,
    $9,
    $10
)
RETURNING id, type, title, message, metadata, is_read, created_at, group_key, group_count, is_grouped, target_type, target_id;
