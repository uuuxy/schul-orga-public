-- +goose Up
-- Am Antrag steht, ob die Mail an eine Stelle ankam (store/approval_queries.go); dafür sucht die Datenbank
-- die Mails zu einem Antrag.
CREATE INDEX IF NOT EXISTS idx_mail_queue_task_id ON mail_queue(task_id);

-- +goose Down
DROP INDEX IF EXISTS idx_mail_queue_task_id;
