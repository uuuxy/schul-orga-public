-- +goose Up
-- +goose StatementBegin
-- Remove plaintext token columns now that all token lookups use the hash columns.
-- Prerequisites: migration 041 (backfill) must be applied and
-- verify_token_hash_rollout.sh must report PASS.
ALTER TABLE tasks DROP COLUMN IF EXISTS approval_token;
ALTER TABLE tasks DROP COLUMN IF EXISTS tracking_token;
ALTER TABLE task_approvals DROP COLUMN IF EXISTS token;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE tasks ADD COLUMN IF NOT EXISTS approval_token TEXT;
ALTER TABLE tasks ADD COLUMN IF NOT EXISTS tracking_token TEXT;
ALTER TABLE task_approvals ADD COLUMN IF NOT EXISTS token TEXT;
-- +goose StatementEnd
