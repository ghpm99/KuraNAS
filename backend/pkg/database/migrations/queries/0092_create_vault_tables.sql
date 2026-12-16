CREATE TABLE IF NOT EXISTS vault_config (
    id SMALLINT PRIMARY KEY CHECK (id = 1),
    totp_secret_ciphertext BYTEA,
    pending_totp_secret_ciphertext BYTEA,
    pending_created_at TIMESTAMPTZ,
    confirmed_at TIMESTAMPTZ,
    last_used_step BIGINT NOT NULL DEFAULT 0,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO vault_config (id) VALUES (1) ON CONFLICT (id) DO NOTHING;

CREATE TABLE IF NOT EXISTS vault_recovery_code (
    id SERIAL PRIMARY KEY,
    salt BYTEA NOT NULL,
    code_hash BYTEA NOT NULL,
    used_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS vault_item (
    id SERIAL PRIMARY KEY,
    content_ciphertext BYTEA NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
