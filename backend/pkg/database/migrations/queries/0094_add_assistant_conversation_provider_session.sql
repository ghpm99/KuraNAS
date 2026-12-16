ALTER TABLE assistant_conversations
    ADD COLUMN IF NOT EXISTS provider_session_id TEXT,
    ADD COLUMN IF NOT EXISTS provider_session_provider TEXT;
