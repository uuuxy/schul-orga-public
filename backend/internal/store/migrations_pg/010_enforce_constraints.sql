-- +goose Up
-- 1. Data Cleanup: Ensure no NULLs exist before adding constraints
UPDATE tasks SET status = 'Open' WHERE status IS NULL;
UPDATE tasks SET created_at = NOW() WHERE created_at IS NULL;
UPDATE tasks SET title = 'Ohne Titel' WHERE title IS NULL;
UPDATE tasks SET requestor_email = '' WHERE requestor_email IS NULL;

-- 2. Add NOT NULL constraints
ALTER TABLE tasks ALTER COLUMN status SET NOT NULL;
ALTER TABLE tasks ALTER COLUMN created_at SET NOT NULL;
ALTER TABLE tasks ALTER COLUMN title SET NOT NULL;
ALTER TABLE tasks ALTER COLUMN requestor_email SET NOT NULL;

-- 3. Set Default Values
ALTER TABLE tasks ALTER COLUMN status SET DEFAULT 'Open';
ALTER TABLE tasks ALTER COLUMN created_at SET DEFAULT NOW();

-- +goose Down
-- Revert constraints and defaults
ALTER TABLE tasks ALTER COLUMN status DROP DEFAULT;
ALTER TABLE tasks ALTER COLUMN created_at DROP DEFAULT;

ALTER TABLE tasks ALTER COLUMN status DROP NOT NULL;
ALTER TABLE tasks ALTER COLUMN created_at DROP NOT NULL;
ALTER TABLE tasks ALTER COLUMN title DROP NOT NULL;
ALTER TABLE tasks ALTER COLUMN requestor_email DROP NOT NULL;
