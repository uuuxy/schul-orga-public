-- +goose Up
ALTER TABLE mail_queue ADD COLUMN task_id INT REFERENCES tasks(id) ON DELETE SET NULL;

-- +goose Down
ALTER TABLE mail_queue DROP COLUMN task_id;
