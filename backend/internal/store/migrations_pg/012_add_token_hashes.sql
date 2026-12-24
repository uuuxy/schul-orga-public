-- +goose Up
-- Add hash columns for tokens
ALTER TABLE tasks ADD COLUMN approval_token_hash TEXT;
ALTER TABLE tasks ADD COLUMN tracking_token_hash TEXT;
ALTER TABLE task_approvals ADD COLUMN token_hash TEXT;

-- Create index for faster lookups
CREATE INDEX idx_tasks_approval_token_hash ON tasks(approval_token_hash);
CREATE INDEX idx_tasks_tracking_token_hash ON tasks(tracking_token_hash);
CREATE INDEX idx_task_approvals_token_hash ON task_approvals(token_hash);

-- +goose Down
DROP INDEX idx_task_approvals_token_hash;
DROP INDEX idx_tasks_tracking_token_hash;
DROP INDEX idx_tasks_approval_token_hash;

ALTER TABLE task_approvals DROP COLUMN token_hash;
ALTER TABLE tasks DROP COLUMN tracking_token_hash;
ALTER TABLE tasks DROP COLUMN approval_token_hash;
