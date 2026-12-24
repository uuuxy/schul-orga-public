-- +goose Up
CREATE TABLE IF NOT EXISTS teacher_qualifications (
    user_id INT REFERENCES users(id) ON DELETE CASCADE,
    subject_id INT REFERENCES subjects(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    PRIMARY KEY (user_id, subject_id)
);

ALTER TABLE wishes ADD COLUMN IF NOT EXISTS is_qualified BOOLEAN DEFAULT TRUE;

-- +goose Down
ALTER TABLE wishes DROP COLUMN IF EXISTS is_qualified;
DROP TABLE IF EXISTS teacher_qualifications;
