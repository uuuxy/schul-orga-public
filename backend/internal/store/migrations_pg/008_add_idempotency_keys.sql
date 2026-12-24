-- +goose Up
-- Tabelle für Idempotenz-Keys (verhindert doppelte Request-Verarbeitung)
CREATE TABLE IF NOT EXISTS idempotency_keys (
    key_hash VARCHAR(64) PRIMARY KEY,
    status_code INT NOT NULL,
    response_body BYTEA,
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Index für schnelles Aufräumen abgelaufener Einträge
CREATE INDEX IF NOT EXISTS idx_idempotency_keys_expires ON idempotency_keys(expires_at);

-- +goose Down
DROP INDEX IF EXISTS idx_idempotency_keys_expires;
DROP TABLE IF EXISTS idempotency_keys;
