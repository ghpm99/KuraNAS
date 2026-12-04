SELECT id, conversation_id, role, content, status, created_at
FROM assistant_messages
WHERE id = $1 AND conversation_id = $2;
