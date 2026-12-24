-- +goose Up
-- Jede Stelle ist an einem Antrag einmal beteiligt. Fragten zwei Leute dieselbe Stelle im selben
-- Augenblick an, stand sie doppelt da, und der Antrag wartete auf beide. Von doppelten bleibt die mit
-- Antwort, sonst die erste.
DELETE FROM task_approvals a USING task_approvals b
WHERE a.task_id = b.task_id AND a.role = b.role AND a.id <> b.id
  AND (a.status NOT IN ('Approved', 'Rejected'), a.id) > (b.status NOT IN ('Approved', 'Rejected'), b.id);
ALTER TABLE task_approvals ADD CONSTRAINT task_approvals_stelle_einmal UNIQUE (task_id, role);
-- Der eigene Index auf task_id steckt jetzt in dem der Regel.
DROP INDEX IF EXISTS idx_task_approvals_task_id;

-- +goose Down
ALTER TABLE task_approvals DROP CONSTRAINT task_approvals_stelle_einmal;
CREATE INDEX IF NOT EXISTS idx_task_approvals_task_id ON task_approvals(task_id);
