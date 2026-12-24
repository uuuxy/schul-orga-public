-- +goose Up
CREATE TABLE IF NOT EXISTS school_years (year VARCHAR(10) PRIMARY KEY, is_published BOOLEAN DEFAULT false);
INSERT INTO school_years (year) VALUES ('24/25'), ('25/26') ON CONFLICT DO NOTHING;
-- +goose Down
DROP TABLE IF EXISTS school_years;
