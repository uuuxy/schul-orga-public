-- +goose Up
-- +goose StatementBegin
-- Ensure digest() is available for SHA-256 backfill.
CREATE EXTENSION IF NOT EXISTS pgcrypto;

-- Backfill main approval token hashes from legacy plaintext tokens.
UPDATE tasks
SET approval_token_hash = encode(digest(approval_token, 'sha256'), 'hex')
WHERE approval_token IS NOT NULL
  AND approval_token <> ''
  AND (approval_token_hash IS NULL OR approval_token_hash = '');

-- Backfill tracking token hashes from legacy plaintext tokens.
UPDATE tasks
SET tracking_token_hash = encode(digest(tracking_token, 'sha256'), 'hex')
WHERE tracking_token IS NOT NULL
  AND tracking_token <> ''
  AND (tracking_token_hash IS NULL OR tracking_token_hash = '');

-- Backfill secondary approval token hashes from legacy plaintext tokens.
UPDATE task_approvals
SET token_hash = encode(digest(token, 'sha256'), 'hex')
WHERE token IS NOT NULL
  AND token <> ''
  AND (token_hash IS NULL OR token_hash = '');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Revert only the backfilled hash values that correspond to still-present plaintext tokens.
UPDATE tasks
SET approval_token_hash = NULL
WHERE approval_token IS NOT NULL
  AND approval_token <> '';

UPDATE tasks
SET tracking_token_hash = NULL
WHERE tracking_token IS NOT NULL
  AND tracking_token <> '';

UPDATE task_approvals
SET token_hash = NULL
WHERE token IS NOT NULL
  AND token <> '';
-- +goose StatementEnd