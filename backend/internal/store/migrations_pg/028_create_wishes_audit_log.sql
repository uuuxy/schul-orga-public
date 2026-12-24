-- +goose Up
CREATE TABLE IF NOT EXISTS wishes_audit_log (
    id SERIAL PRIMARY KEY,
    wish_id INTEGER NOT NULL,
    changed_by_user_id INTEGER,
    old_class_id INTEGER,
    new_class_id INTEGER,
    old_subject_id INTEGER,
    new_subject_id INTEGER,
    old_priority INTEGER,
    new_priority INTEGER,
    action VARCHAR(20) NOT NULL DEFAULT 'UPDATE',
    action_timestamp TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_audit_wish_id ON wishes_audit_log(wish_id);
CREATE INDEX IF NOT EXISTS idx_audit_timestamp ON wishes_audit_log(action_timestamp);

-- +goose Down
DROP TABLE IF EXISTS wishes_audit_log;
