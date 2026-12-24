-- +goose Up
-- Add generated tsvector column for full-text search
ALTER TABLE tasks ADD COLUMN search_vector tsvector
GENERATED ALWAYS AS (
    setweight(to_tsvector('simple', coalesce(title, '')), 'A') ||
    setweight(to_tsvector('simple', coalesce(teacher_code, '')), 'B') ||
    setweight(to_tsvector('simple', coalesce(class, '')), 'C') ||
    setweight(to_tsvector('simple', coalesce(requestor_email, '')), 'D')
) STORED;

CREATE INDEX idx_tasks_search_vector ON tasks USING GIN(search_vector);

-- +goose Down
DROP INDEX IF EXISTS idx_tasks_search_vector;
ALTER TABLE tasks DROP COLUMN IF EXISTS search_vector;
