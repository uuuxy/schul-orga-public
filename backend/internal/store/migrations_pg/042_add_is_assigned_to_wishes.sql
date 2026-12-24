-- +goose Up
ALTER TABLE wishes ADD COLUMN IF NOT EXISTS is_assigned BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE wishes ADD COLUMN IF NOT EXISTS assigned_by TEXT NOT NULL DEFAULT '';
CREATE INDEX IF NOT EXISTS idx_wishes_is_assigned ON wishes(is_assigned) WHERE is_assigned = TRUE;

-- +goose Down
DROP INDEX IF EXISTS idx_wishes_is_assigned;
ALTER TABLE wishes DROP COLUMN IF EXISTS assigned_by;
ALTER TABLE wishes DROP COLUMN IF EXISTS is_assigned;
