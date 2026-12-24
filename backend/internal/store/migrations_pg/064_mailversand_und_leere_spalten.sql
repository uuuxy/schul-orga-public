-- +goose Up
-- Der Text einer Mail steht neben ihrem HTML, statt beim Versand daraus geraten zu werden.
ALTER TABLE mail_queue ADD COLUMN text TEXT NOT NULL DEFAULT '';

-- Eine Mail „in Arbeit“ kommt ab jetzt nach zehn Minuten noch einmal dran. Was aus früheren
-- Abstürzen so liegen blieb, ist längst überholt und geht nicht mehr hinaus.
UPDATE mail_queue
SET status = 'FAILED_PERMANENT', last_error = 'liegen geblieben', updated_at = NOW()
WHERE status = 'PROCESSING';

-- Diese Tabelle und diese Spalten hat nie jemand gefüllt. Die Stunden eines Fachs stehen in der
-- Stundentafel, den Zweig eines Antrags sagen seine Klassen.
DROP TABLE rate_limits;
ALTER TABLE tasks DROP COLUMN branch;
ALTER TABLE subjects DROP COLUMN is_specialty, DROP COLUMN hours_per_week;

-- +goose Down
ALTER TABLE subjects ADD COLUMN is_specialty BOOLEAN DEFAULT FALSE, ADD COLUMN hours_per_week INTEGER DEFAULT 0;
ALTER TABLE tasks ADD COLUMN branch TEXT;
CREATE INDEX idx_tasks_branch ON tasks (branch);
CREATE TABLE rate_limits (key TEXT PRIMARY KEY, count INTEGER, window_start TIMESTAMPTZ);
ALTER TABLE mail_queue DROP COLUMN text;
