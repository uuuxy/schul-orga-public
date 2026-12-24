-- +goose Up
ALTER TABLE subjects ADD COLUMN hours_per_week INTEGER DEFAULT 0;

-- +goose Down
ALTER TABLE subjects DROP COLUMN hours_per_week;
