-- +goose Up
-- Session-Token werden nun gehasht gespeichert. Bestehende Klartext-Sessions entfernen.
DELETE FROM sessions;

-- +goose Down
-- Keine Rückmigration für Sessions vorgesehen.