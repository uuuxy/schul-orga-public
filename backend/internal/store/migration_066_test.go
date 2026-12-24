package store

import (
	"testing"

	"github.com/pressly/goose/v3"
)

// Eine einzige Zeile ohne Zeitpunkt ließ die ganze Liste der Anträge scheitern. Die Migration füllt
// auf, was fehlt; danach nimmt die Datenbank so eine Zeile nicht mehr an.
func TestMigration066_Pflichtfelder(t *testing.T) {
	s := NewTestStore(t)
	if err := goose.DownTo(s.db, "migrations_pg", 65); err != nil {
		t.Fatalf("zurück auf 065: %v", err)
	}
	// Der Weg zurück lässt die Regeln stehen; für den Test wie in einer Datenbank von früher.
	_, err := s.db.Exec(`
		ALTER TABLE tasks ALTER COLUMN class DROP NOT NULL, ALTER COLUMN teacher_code DROP NOT NULL;
		ALTER TABLE attachments ALTER COLUMN created_at DROP NOT NULL, ALTER COLUMN created_at DROP DEFAULT;
		ALTER TABLE task_approvals ALTER COLUMN created_at DROP NOT NULL, ALTER COLUMN created_at DROP DEFAULT;`)
	pruefe(t, err)
	var id int
	pruefe(t, s.db.QueryRow(`
		INSERT INTO tasks (title, description, requestor_email, status, category, class, teacher_code, created_at)
		VALUES ('Alt', '', 'lk@schule.test', 'Open', 'Sonstiges', NULL, NULL, NOW()) RETURNING id`).Scan(&id))
	_, err = s.db.Exec(`
		INSERT INTO attachments (task_id, filename, path, file_type, created_at) VALUES ($1, 'Plan.pdf', 'x.pdf', 'application/pdf', NULL)`, id)
	pruefe(t, err)
	_, err = s.db.Exec(`
		INSERT INTO task_approvals (task_id, role, email, status, created_at) VALUES ($1, 'Technik', 'technik@schule.test', 'PendingApproval', NULL)`, id)
	pruefe(t, err)

	if err := goose.UpTo(s.db, "migrations_pg", 66); err != nil {
		t.Fatalf("Migration 066: %v", err)
	}
	antrag, err := s.GetTaskByID(t.Context(), id)
	pruefe(t, err)
	if len(antrag.Attachments) != 1 || len(antrag.Approvals) != 1 {
		t.Errorf("Anhänge %d, Beteiligungen %d, erwartet je eine", len(antrag.Attachments), len(antrag.Approvals))
	}
	if _, err := s.db.Exec(`UPDATE attachments SET created_at = NULL`); err == nil {
		t.Error("die Datenbank nimmt einen Anhang ohne Zeitpunkt an")
	}
}
