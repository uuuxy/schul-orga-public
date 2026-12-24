-- +goose Up
-- Migration 031: Teacher Profiles mit interested_in JSONB
CREATE TABLE IF NOT EXISTS teacher_profiles (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE,
    interested_in JSONB NOT NULL DEFAULT '[]',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_teacher_profiles_user_id ON teacher_profiles(user_id);

-- +goose Down
DROP INDEX IF EXISTS idx_teacher_profiles_user_id;
DROP TABLE IF EXISTS teacher_profiles;

