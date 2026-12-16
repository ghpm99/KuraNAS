SELECT COALESCE(provider_session_id, ''), COALESCE(provider_session_provider, '')
FROM assistant_conversations
WHERE id = $1;
