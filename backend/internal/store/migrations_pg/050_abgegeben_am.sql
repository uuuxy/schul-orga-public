-- +goose Up
-- Wann eine Lehrkraft ihre Einsatzwünsche abgegeben hat (Assistent, letzter Schritt). Leer,
-- solange sie nicht abgegeben hat; erneutes Absenden setzt die Zeit neu.
ALTER TABLE wunschzettel ADD COLUMN IF NOT EXISTS abgegeben_am TIMESTAMPTZ;

-- +goose Down
ALTER TABLE wunschzettel DROP COLUMN IF EXISTS abgegeben_am;
