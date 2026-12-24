-- +goose Up
-- +goose StatementBegin
-- Der Verlauf eines Antrags wird aufgezeichnet statt nachträglich zusammengesetzt
-- (docs/OFFEN.md, Schritt 8): ein Protokoll, das nur wächst. Jede Änderung an einem Antrag
-- schreibt ihr Ereignis in derselben Transaktion (store/ereignisse.go). Die Reihenfolge ist die
-- der Aufzeichnung (id), nicht die Uhrzeit: Bei übernommenen Altdaten ist sie manchmal
-- unbekannt.
CREATE TABLE task_ereignisse (
    id      BIGSERIAL PRIMARY KEY,
    task_id INTEGER NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    art     TEXT NOT NULL CHECK (art IN (
                'eingereicht', 'angefragt', 'informiert', 'zugestimmt', 'einwand',
                'stelle_entfernt', 'geaendert', 'genehmigt', 'abgelehnt',
                'wieder_geoeffnet', 'zurueckgezogen')),
    stelle  TEXT NOT NULL DEFAULT '', -- die beteiligte Stelle, bei Ereignissen einer Stelle
    text    TEXT NOT NULL DEFAULT '', -- Kommentar, Einwand, Begründung, was geändert wurde
    wer     TEXT NOT NULL DEFAULT '', -- Adresse dessen, der gehandelt hat, soweit bekannt
    zeit    TIMESTAMPTZ DEFAULT NOW() -- leer nur bei Altdaten ohne Zeitpunkt
);
CREATE INDEX idx_task_ereignisse_task ON task_ereignisse(task_id, id);

-- Ändern lässt sich ein Eintrag nicht. Gelöscht wird er nur mit seinem Antrag.
CREATE FUNCTION task_ereignisse_unveraenderlich() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'task_ereignisse: Das Protokoll wird ergänzt, nicht geändert';
END;
$$;
CREATE TRIGGER task_ereignisse_unveraenderlich BEFORE UPDATE ON task_ereignisse
    FOR EACH ROW EXECUTE FUNCTION task_ereignisse_unveraenderlich();

-- Altdaten: derselbe Verlauf, den die Oberfläche bisher aus Antrag und Beteiligungen
-- zusammensetzte. Was Wiederöffnen früher gelöscht hat, ist verloren. Antworten ohne Zeitpunkt
-- (aus den Notizen übernommen, Migration 051) stehen dort, wo die Oberfläche sie zeigte: bei
-- der Anfrage. Eine Begründung der Genehmigung stand nur in den Notizen und bleibt dort.
INSERT INTO task_ereignisse (task_id, art, stelle, text, wer, zeit)
SELECT task_id, art, stelle, text, wer, zeit FROM (
    SELECT id AS task_id, 'eingereicht' AS art, '' AS stelle, '' AS text,
           COALESCE(requestor_email, '') AS wer, created_at AS zeit, created_at AS sortierung, 0 AS rang
    FROM tasks
    UNION ALL
    SELECT task_id, CASE WHEN status = 'Notified' THEN 'informiert' ELSE 'angefragt' END,
           role, '', '', created_at, created_at, 1
    FROM task_approvals
    UNION ALL
    SELECT task_id, CASE WHEN status = 'Approved' THEN 'zugestimmt' ELSE 'einwand' END,
           role, COALESCE(comment, ''), COALESCE(email, ''), resolved_at,
           COALESCE(resolved_at, created_at), 2
    FROM task_approvals
    WHERE status IN ('Approved', 'Rejected')
    UNION ALL
    SELECT id, CASE status WHEN 'Approved' THEN 'genehmigt' WHEN 'Rejected' THEN 'abgelehnt' ELSE 'zurueckgezogen' END,
           '', CASE WHEN status = 'Rejected' THEN COALESCE(rejection_reason, '') ELSE '' END,
           CASE WHEN status = 'Withdrawn' THEN COALESCE(requestor_email, '') ELSE '' END,
           decision_at, COALESCE(decision_at, created_at), 3
    FROM tasks
    WHERE status IN ('Approved', 'Rejected', 'Withdrawn')
) alt
ORDER BY task_id, sortierung NULLS FIRST, rang;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE task_ereignisse;
DROP FUNCTION task_ereignisse_unveraenderlich();
-- +goose StatementEnd
