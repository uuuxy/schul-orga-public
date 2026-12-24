-- +goose Up
-- Was das Programm immer gefüllt erwartet, nimmt die Datenbank nicht mehr leer an. Vorher ließ eine
-- einzige Zeile ohne Zeitpunkt die ganze Liste der Anträge scheitern.
UPDATE tasks SET description = COALESCE(description, ''), class = COALESCE(class, ''),
    teacher_code = COALESCE(teacher_code, ''), category = COALESCE(category, '')
WHERE description IS NULL OR class IS NULL OR teacher_code IS NULL OR category IS NULL;
ALTER TABLE tasks
    ALTER COLUMN description SET DEFAULT '', ALTER COLUMN description SET NOT NULL,
    ALTER COLUMN class SET DEFAULT '', ALTER COLUMN class SET NOT NULL,
    ALTER COLUMN teacher_code SET DEFAULT '', ALTER COLUMN teacher_code SET NOT NULL,
    ALTER COLUMN category SET DEFAULT '', ALTER COLUMN category SET NOT NULL;

DELETE FROM attachments WHERE path IS NULL OR filename IS NULL;
UPDATE attachments SET created_at = COALESCE(created_at, NOW()), file_type = COALESCE(file_type, '')
WHERE created_at IS NULL OR file_type IS NULL;
ALTER TABLE attachments
    ALTER COLUMN filename SET NOT NULL, ALTER COLUMN path SET NOT NULL, ALTER COLUMN file_type SET NOT NULL,
    ALTER COLUMN created_at SET DEFAULT NOW(), ALTER COLUMN created_at SET NOT NULL;

DELETE FROM task_approvals WHERE task_id IS NULL OR role IS NULL;
UPDATE task_approvals SET created_at = COALESCE(created_at, NOW()), status = COALESCE(status, 'PendingApproval')
WHERE created_at IS NULL OR status IS NULL;
ALTER TABLE task_approvals
    ALTER COLUMN task_id SET NOT NULL, ALTER COLUMN role SET NOT NULL, ALTER COLUMN status SET NOT NULL,
    ALTER COLUMN created_at SET DEFAULT NOW(), ALTER COLUMN created_at SET NOT NULL;

DELETE FROM wishes WHERE subject_id IS NULL;
UPDATE wishes SET created_at = COALESCE(created_at, NOW()), priority = COALESCE(priority, 2)
WHERE created_at IS NULL OR priority IS NULL;
ALTER TABLE wishes
    ALTER COLUMN subject_id SET NOT NULL, ALTER COLUMN priority SET NOT NULL,
    ALTER COLUMN created_at SET DEFAULT NOW(), ALTER COLUMN created_at SET NOT NULL;

-- +goose Down
SELECT 1;
