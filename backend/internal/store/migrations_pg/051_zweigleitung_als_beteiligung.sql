-- +goose Up
-- +goose StatementBegin
-- Die Zweigleitung wird eine Stelle wie alle anderen: eine Zeile in task_approvals statt eines
-- Links am Antrag selbst (docs/OFFEN.md, Schritt 8). Geschrieben für beliebige Altdaten:
-- Übernommen wird nur, wofür es einen Beleg gibt, und keine Anweisung kann an einer Zeile
-- scheitern. Die Zeitpunkte alter Antworten sind unbekannt (die Notizen nennen kein Jahr) und
-- bleiben leer.

-- 1. Nach der Zustimmung der Zweigleitung legte der alte Code bei Veranstaltungen und
--    Tagesexkursionen eine Zeile „calendar“ an, ohne Mail und ohne Link. Niemand konnte sie
--    beantworten; nach der neuen Regel hielte sie den Antrag für immer „In Abstimmung“.
DELETE FROM task_approvals WHERE role = 'calendar' AND status = 'PendingApproval';

-- 2. Antworten der Zweigleitung über den alten Link standen nur in den internen Notizen. Je
--    Antrag zählt die letzte Antwort. Ältere Fassungen schrieben eine Ablehnung doppelt
--    („⚠️ Zweigleitung hat abgelehnt: …“ und „Abgelehnt (Magic Link): …“), eine Zustimmung
--    nur, wenn sie einen Kommentar hatte. Die Vermerke anderer Stellen („Technik hat
--    abgelehnt (Magic Link)“) und der Schulleitung („Genehmigt (Dashboard)“) passen nicht.
WITH zeilen AS (
    SELECT t.id AS task_id, t.created_at, z.nr, rtrim(z.zeile, E'\r') AS zeile
    FROM tasks t,
         regexp_split_to_table(t.internal_notes, E'\n') WITH ORDINALITY AS z(zeile, nr)
    WHERE t.internal_notes ~ '(Zweigleitung hat abgelehnt: |\] Abgelehnt \(Magic Link\)|\] Genehmigt \(Magic Link\))'
), antworten AS (
    SELECT DISTINCT ON (task_id)
           task_id, created_at,
           CASE WHEN zeile ~ '\] Genehmigt \(Magic Link\)' THEN 'Approved' ELSE 'Rejected' END AS status,
           COALESCE(substring(zeile from '(?:Zweigleitung hat abgelehnt|\] Abgelehnt \(Magic Link\)|\] Genehmigt \(Magic Link\)): (.*)$'), '') AS kommentar
    FROM zeilen
    WHERE zeile ~ '(Zweigleitung hat abgelehnt: |\] Abgelehnt \(Magic Link\)|\] Genehmigt \(Magic Link\))'
    ORDER BY task_id, nr DESC
)
INSERT INTO task_approvals (task_id, role, email, status, created_at, comment)
SELECT task_id, 'Zweigleitung', '', status, created_at, kommentar FROM antworten;

-- 3. Offene Links der Zweigleitung ziehen um und gelten weiter: derselbe Hash, also derselbe
--    Link aus der Mail. Nur bei unentschiedenen Anträgen, denn nach einer Entscheidung nahm
--    der alte Link keine Antwort mehr an. Auch bei „Zur Entscheidung“: Dorthin sprang ein
--    Antrag, wenn eine andere Stelle vor der Zweigleitung antwortete, und ihr Link war tot.
--    Ein leerer Hash heißt „kein Link“. Ohne Ablauf (Wiederöffnen leerte ihn) gilt die alte
--    Frist von 14 Tagen ab Einreichung.
INSERT INTO task_approvals (task_id, role, email, status, token_hash, created_at, expires_at)
SELECT id, 'Zweigleitung', '', 'PendingApproval', approval_token_hash, created_at,
       COALESCE(approval_token_expires, created_at + INTERVAL '14 days')
FROM tasks
WHERE status IN ('Open', 'PendingApproval')
  AND approval_token_hash IS NOT NULL AND approval_token_hash <> ''
  AND COALESCE(internal_notes, '') !~ '(Zweigleitung hat abgelehnt: |\] Abgelehnt \(Magic Link\)|\] Genehmigt \(Magic Link\))';

-- 4. Bei unentschiedenen Anträgen stand im Ablehnungsgrund nur, was Stellen eingewandt
--    hatten. Das steht in ihren Zeilen; die Lehrkraft las es als „Grund für Ablehnung“.
UPDATE tasks SET rejection_reason = NULL
WHERE status IN ('Open', 'PendingApproval') AND rejection_reason IS NOT NULL;

-- 5. Der Stand folgt aus den Beteiligungen, dieselbe Regel wie standAusBeteiligungen
--    (store/beteiligung.go): „In Abstimmung“, solange eine Stelle, die zustimmen muss, noch
--    nicht geantwortet hat, sonst „Zur Entscheidung“.
UPDATE tasks t
SET status = CASE WHEN EXISTS (
        SELECT 1 FROM task_approvals a WHERE a.task_id = t.id AND a.status = 'PendingApproval'
    ) THEN 'PendingApproval' ELSE 'Open' END
WHERE t.status IN ('Open', 'PendingApproval');

-- 6. Der Link am Antrag ist leer oder umgezogen.
ALTER TABLE tasks DROP COLUMN IF EXISTS approval_token_hash;
ALTER TABLE tasks DROP COLUMN IF EXISTS approval_token_expires;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE tasks ADD COLUMN IF NOT EXISTS approval_token_hash TEXT;
ALTER TABLE tasks ADD COLUMN IF NOT EXISTS approval_token_expires TIMESTAMPTZ;
CREATE INDEX IF NOT EXISTS idx_tasks_approval_token_hash ON tasks(approval_token_hash);

-- Die alte Fassung kennt den offenen Link der Zweigleitung nur am Antrag.
UPDATE tasks t
SET approval_token_hash = a.token_hash, approval_token_expires = a.expires_at
FROM task_approvals a
WHERE a.task_id = t.id AND a.role = 'Zweigleitung' AND a.status = 'PendingApproval'
  AND a.token_hash IS NOT NULL;
DELETE FROM task_approvals a USING tasks t
WHERE a.task_id = t.id AND a.token_hash = t.approval_token_hash;
-- +goose StatementEnd
