-- +goose Up
ALTER TABLE task_approvals ADD COLUMN IF NOT EXISTS expires_at TIMESTAMP WITH TIME ZONE;
UPDATE task_approvals
SET expires_at = created_at + INTERVAL '7 days'
WHERE expires_at IS NULL;

-- +goose Down
ALTER TABLE task_approvals DROP COLUMN IF EXISTS expires_at;
