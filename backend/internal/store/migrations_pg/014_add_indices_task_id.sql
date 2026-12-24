-- +goose Up
CREATE INDEX IF NOT EXISTS idx_task_approvals_task_id ON task_approvals(task_id);
CREATE INDEX IF NOT EXISTS idx_attachments_task_id ON attachments(task_id);

-- +goose Down
DROP INDEX IF EXISTS idx_attachments_task_id;
DROP INDEX IF EXISTS idx_task_approvals_task_id;
