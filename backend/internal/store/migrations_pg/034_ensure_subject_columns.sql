-- +goose Up
ALTER TABLE subjects ADD COLUMN IF NOT EXISTS is_special_role BOOLEAN DEFAULT FALSE;
ALTER TABLE subjects ADD COLUMN IF NOT EXISTS hours_per_week INTEGER DEFAULT 0;

-- +goose Down
ALTER TABLE subjects DROP COLUMN IF EXISTS hours_per_week;
ALTER TABLE subjects DROP COLUMN IF EXISTS is_special_role;