package store

import (
	"context"
	"testing"

	"github.com/pressly/goose/v3"

	"schul-orga/backend/internal/domain"
)

// Eine Stelle stand doppelt am Antrag, wenn zwei sie im selben Augenblick anfragten. Von doppelten
// bleibt die mit Antwort, sonst die erste; danach bleibt eine zweite Anfrage ohne Wirkung.
func TestMigration071_StelleEinmalJeAntrag(t *testing.T) {
	s := NewTestStore(t)
	ctx := context.Background()
	id := antragMitStellen(t, s, stelle("Hausmeister", domain.StatusPendingApproval), stelle("Technik", domain.StatusPendingApproval))
	if err := goose.DownTo(s.db, "migrations_pg", 70); err != nil {
		t.Fatalf("zurück auf 070: %v", err)
	}
	_, err := s.db.Exec(`
		INSERT INTO task_approvals (task_id, role, email, status) VALUES
			($1, 'Hausmeister', 'zweite@schule.test', 'PendingApproval'), ($1, 'Hausmeister', 'dritte@schule.test', 'PendingApproval'),
			($1, 'Technik', 'technik@schule.test', 'Approved'), ($1, 'Technik', 'technik@schule.test', 'Rejected')`, id)
	pruefe(t, err)

	if err := goose.UpTo(s.db, "migrations_pg", 71); err != nil {
		t.Fatalf("Migration 071: %v", err)
	}
	if got := stellenAls(t, s, id); got != "Hausmeister PendingApproval, Technik Approved" {
		t.Errorf("Stellen: %s", got)
	}
	antrag, err := s.GetTaskByID(ctx, id)
	pruefe(t, err)
	if len(antrag.Approvals) > 0 && antrag.Approvals[0].Email != "hausmeister@schule.test" {
		t.Errorf("geblieben ist nicht die erste Anfrage: %+v", antrag.Approvals[0])
	}

	vorher := len(antrag.Verlauf)
	noch := stelle("Hausmeister", domain.StatusPendingApproval)
	noch.TaskID, noch.Token = id, "zweiter-link"
	pruefe(t, s.CreateTaskApproval(ctx, noch, "sl@schule.test"))
	if antrag, err = s.GetTaskByID(ctx, id); err != nil || len(antrag.Approvals) != 2 || len(antrag.Verlauf) != vorher {
		t.Errorf("zweite Anfrage: %d Stellen, %d Ereignisse statt %d (%v)", len(antrag.Approvals), len(antrag.Verlauf), vorher, err)
	}
}
