-- +goose Up
-- Add index on status and category for active tasks (archived_at IS NULL).
-- This optimizes GetTaskCounts (dashboard) and GetTasksPaginated (list view).
CREATE INDEX IF NOT EXISTS idx_tasks_status_category_active ON tasks(status, category) WHERE archived_at IS NULL;

-- +goose Down
DROP INDEX IF EXISTS idx_tasks_status_category_active;
