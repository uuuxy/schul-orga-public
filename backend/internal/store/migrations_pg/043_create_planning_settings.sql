-- +goose Up
-- Migration 043: Planning settings for submission phase control
CREATE TABLE IF NOT EXISTS planning_settings (
    id SERIAL PRIMARY KEY,
    school_year VARCHAR(10) NOT NULL UNIQUE,
    is_active BOOLEAN NOT NULL DEFAULT false,
    submission_deadline TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO planning_settings (school_year) VALUES ('25/26') ON CONFLICT DO NOTHING;

-- +goose Down
DROP TABLE IF EXISTS planning_settings;
