-- +goose Up
-- Fügt einen UNIQUE CONSTRAINT auf (email, school_year) hinzu, damit
-- SaveWunschzettel mit INSERT ... ON CONFLICT atomar funktioniert.
-- Verhindert Duplikate bei gleichzeitigen Zugriffen (Race Condition Fix).

-- Schritt 1: Duplikate bereinigen – behalte pro (email, school_year) nur den neuesten Eintrag
DELETE FROM wunschzettel
WHERE id NOT IN (
    SELECT MAX(id) FROM wunschzettel GROUP BY email, school_year
);

-- Schritt 2: Unique Index anlegen
CREATE UNIQUE INDEX IF NOT EXISTS idx_wunschzettel_email_school_year
    ON wunschzettel (email, school_year);

-- +goose Down
DROP INDEX IF EXISTS idx_wunschzettel_email_school_year;
