ALTER TABLE ai_providers DROP CONSTRAINT IF EXISTS ai_providers_name_check;

ALTER TABLE ai_providers ADD CONSTRAINT ai_providers_name_check CHECK (
    name IN ('ollama', 'openai', 'anthropic', 'claude_cli')
);
