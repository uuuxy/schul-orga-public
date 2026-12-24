-- +goose Up
-- Add index on archived_at because almost every query filters by "archived_at IS NULL"
-- This is critical for performance as the table grows.
CREATE INDEX IF NOT EXISTS idx_tasks_archived_at ON tasks(archived_at);

-- +goose Down
DROP INDEX IF EXISTS idx_tasks_archived_at;
