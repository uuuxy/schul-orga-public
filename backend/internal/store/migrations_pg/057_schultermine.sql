-- +goose Up
-- +goose StatementBegin
-- Schultermine je Kategorie (docs/OFFEN.md, Schritt 9 „Aufräumen“): Welche Antragsarten in den
-- Kalender-Export, unter „Termine nach Zweig“ und in die Übersicht der Zweigleitung kommen, stand
-- fest im Code (IsCalendarRelevant, buildBranchFilter, BranchesView). Jetzt stellt die
-- Schulleitung es je Kategorie ein; vorbelegt mit den Antragsarten, die bisher exportiert wurden.
ALTER TABLE categories ADD COLUMN schultermin BOOLEAN NOT NULL DEFAULT false;
UPDATE categories SET schultermin = true WHERE name IN ('Tagesexkursion', 'Veranstaltung', 'Weihnachtsfeier');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE categories DROP COLUMN schultermin;
-- +goose StatementEnd
