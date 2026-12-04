INSERT INTO assistant_messages (conversation_id, role, content, status)
VALUES ($1, $2, $3, $4)
RETURNING id, conversation_id, role, content, status, created_at;
