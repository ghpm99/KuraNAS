CREATE TABLE IF NOT EXISTS ai_usage_call (
    id BIGSERIAL PRIMARY KEY,
    provider VARCHAR(64) NOT NULL,
    function VARCHAR(64) NOT NULL,
    called_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    succeeded BOOLEAN NOT NULL,
    input_tokens INTEGER,
    output_tokens INTEGER,
    latency_ms INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_ai_usage_call_called_at ON ai_usage_call (called_at DESC);
