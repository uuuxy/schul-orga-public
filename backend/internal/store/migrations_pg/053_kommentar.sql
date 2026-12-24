-- +goose Up
-- Kommentare stehen im Verlauf für alle Beteiligten, interne Notizen bleiben bei der
-- Schulleitung (docs/OFFEN.md, Schritt 8). Das Protokoll bekommt dafür die Art „kommentar“.
ALTER TABLE task_ereignisse DROP CONSTRAINT task_ereignisse_art_check;
ALTER TABLE task_ereignisse ADD CONSTRAINT task_ereignisse_art_check CHECK (art IN (
    'eingereicht', 'angefragt', 'informiert', 'zugestimmt', 'einwand',
    'stelle_entfernt', 'geaendert', 'genehmigt', 'abgelehnt',
    'wieder_geoeffnet', 'zurueckgezogen', 'kommentar'));

-- +goose Down
DELETE FROM task_ereignisse WHERE art = 'kommentar';
ALTER TABLE task_ereignisse DROP CONSTRAINT task_ereignisse_art_check;
ALTER TABLE task_ereignisse ADD CONSTRAINT task_ereignisse_art_check CHECK (art IN (
    'eingereicht', 'angefragt', 'informiert', 'zugestimmt', 'einwand',
    'stelle_entfernt', 'geaendert', 'genehmigt', 'abgelehnt',
    'wieder_geoeffnet', 'zurueckgezogen'));
