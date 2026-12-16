UPDATE assistant_conversations
SET provider_session_id = NULLIF($2, ''),
    provider_session_provider = NULLIF($3, '')
WHERE id = $1;
