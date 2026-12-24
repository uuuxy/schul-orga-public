-- +goose Up
-- +goose StatementBegin
-- Regeln je Kategorie (docs/OFFEN.md, Schritt 8): welche Stellen ein Antrag von Anfang an
-- braucht, statt fest im Code (RequiresApproval). Die Stellen sind die Zeilen in departments mit
-- art 'stelle', die Zweige (art 'zweig') sagen, wer für welche Klassen die Zweigleitung ist. Wer
-- eine Stelle nur zur Kenntnis bekommt, steht an der Stelle (zur_kenntnis) statt im Code.
ALTER TABLE departments ADD COLUMN art TEXT NOT NULL DEFAULT 'stelle' CHECK (art IN ('stelle', 'zweig'));
ALTER TABLE departments ADD COLUMN zur_kenntnis BOOLEAN NOT NULL DEFAULT false;

-- Die Zeilen legt jetzt die Migration an (vorher nur der Start); vorhandene bleiben, wie sie sind.
INSERT INTO departments (id, name, manager_email, description) VALUES
    ('unterstufe', 'Unterstufe', '', 'Klassen 5-6'),
    ('realschule', 'Realschule', '', 'Klassen 7-10 (Realschule)'),
    ('gymnasium', 'Gymnasium', '', 'Klassen 7-10 (Gymnasium)'),
    ('hauptschule', 'Hauptschule', '', 'Klassen 7-9 (Hauptschule)'),
    ('oberstufe', 'Oberstufe', '', 'Klassen 11-13 (Oberstufe)'),
    ('branch_manager', 'Zweigleitung', '', 'Zuständig nach der Klasse, sonst diese Adresse'),
    ('role_hausmeister', 'Hausmeister', '', 'Gebäudemanagement'),
    ('role_technik', 'Technik', '', 'IT & Veranstaltungstechnik'),
    ('role_sekretariat', 'Sekretariat', '', 'Verwaltung'),
    ('role_schulleitung', 'Schulleitung', '', 'Schulleitung'),
    ('role_stellv_schulleitung', 'Stellv. Schulleitung', '', 'Stellvertretung'),
    ('role_presse', 'Presse / Öffentlichkeit', '', 'Pressemitteilungen'),
    ('role_kalender', 'Kalender-Verwaltung', '', 'Termin-Import')
ON CONFLICT (id) DO NOTHING;
UPDATE departments SET art = 'zweig' WHERE id IN ('unterstufe', 'realschule', 'gymnasium', 'hauptschule', 'oberstufe');
UPDATE departments SET zur_kenntnis = true WHERE id IN ('role_presse', 'role_kalender');

CREATE TABLE kategorie_stellen (
    kategorie_id INTEGER NOT NULL REFERENCES categories(id) ON DELETE CASCADE,
    stelle_id    VARCHAR(50) NOT NULL REFERENCES departments(id) ON DELETE CASCADE,
    PRIMARY KEY (kategorie_id, stelle_id)
);
-- Bisher fest im Code: Eine Tagesexkursion braucht die Zustimmung der Zweigleitung.
INSERT INTO kategorie_stellen (kategorie_id, stelle_id)
SELECT id, 'branch_manager' FROM categories WHERE name = 'Tagesexkursion';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE kategorie_stellen;
ALTER TABLE departments DROP COLUMN zur_kenntnis;
ALTER TABLE departments DROP COLUMN art;
-- +goose StatementEnd
