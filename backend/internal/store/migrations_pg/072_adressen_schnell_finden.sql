-- +goose Up
-- „Meine Anträge“ und „Meine Freigaben“ suchen nach der Adresse, und nach den Freigaben fragt jede Seite,
-- für die Zahl in der Navigation. Ohne Index las Postgres dafür jedes Mal alle Anträge und Beteiligungen.
CREATE INDEX idx_tasks_requestor ON tasks (LOWER(requestor_email));
CREATE INDEX idx_task_approvals_email ON task_approvals (LOWER(email));
CREATE INDEX idx_task_approvals_vertretung ON task_approvals (LOWER(vertretung));

-- +goose Down
DROP INDEX idx_task_approvals_vertretung;
DROP INDEX idx_task_approvals_email;
DROP INDEX idx_tasks_requestor;
