-- +goose Up
-- Speichert den Zeitpunkt des Soft-Deletes für DSGVO-konformes automatisches Löschen.
ALTER TABLE users ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMPTZ;

-- +goose Down
ALTER TABLE users DROP COLUMN IF EXISTS deleted_at;
