-- +goose Up
-- Migration: Fügt Branch-Spalte für effiziente serverseitige Filterung hinzu
ALTER TABLE tasks ADD COLUMN IF NOT EXISTS branch TEXT;
CREATE INDEX IF NOT EXISTS idx_tasks_branch ON tasks(branch);

-- +goose Down
DROP INDEX IF EXISTS idx_tasks_branch;
ALTER TABLE tasks DROP COLUMN IF EXISTS branch;
