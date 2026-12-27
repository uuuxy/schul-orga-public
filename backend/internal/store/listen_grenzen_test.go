package store

import (
	"context"
	"testing"

	"schul-orga/backend/internal/domain"
)

// Die Antragsliste hört nicht still auf. Bis zum 24.12.2026 gab der Store höchstens 100 Anträge her, ohne
// es zu sagen: „Weitere anzeigen“ tat dann nichts mehr, und im Eingang fehlte, was weiter hinten lag.
func TestGetTasksPaginated_SovieleWieVerlangt(t *testing.T) {
	s := NewTestStore(t)
	_, err := s.db.Exec(`INSERT INTO tasks (title, requestor_email)
		SELECT 'Antrag ' || n, 'lehrkraft@schule.test' FROM generate_series(1, 120) n`)
	pruefe(t, err)
	for _, f := range []struct{ seite, anzahl, geliefert int }{{1, 150, 120}, {1, 50, 50}, {3, 50, 20}} {
		liste, err := s.GetTasksPaginated(context.Background(), domain.TaskFilter{}, f.seite, f.anzahl)
		pruefe(t, err)
		if len(liste.Data) != f.geliefert || liste.Meta.TotalItems != 120 {
			t.Errorf("Seite %d zu %d: %d von %d", f.seite, f.anzahl, len(liste.Data), liste.Meta.TotalItems)
		}
	}
}

// „Meine Anträge“ und „Meine Freigaben“ haben eine Grenze. Worauf noch jemand wartet, steht deshalb vor
// allem Entschiedenen, egal wie alt es ist.
func TestEigeneListen_OffenesZuerst(t *testing.T) {
	s := NewTestStore(t)
	ctx := context.Background()
	offen := antragMitStellen(t, s, stelle("Hausmeister", domain.StatusPendingApproval))
	entschieden := antragMitStellen(t, s, stelle("Hausmeister", domain.StatusPendingApproval))
	pruefe(t, s.UpdateTaskStatus(ctx, entschieden, domain.StatusOpen, domain.StatusApproved, "", "leitung@schule.test"))

	antraege, err := s.GetTasksByRequestor(ctx, "lehrkraft@schule.test", 1)
	pruefe(t, err)
	if len(antraege) != 1 || antraege[0].ID != offen {
		t.Errorf("Meine Anträge: %+v, erwartet %d", antraege, offen)
	}
	freigaben, err := s.MeineFreigaben(ctx, "hausmeister@schule.test", 1)
	pruefe(t, err)
	if len(freigaben) != 1 || freigaben[0].Antrag.ID != offen {
		t.Errorf("Meine Freigaben: %+v, erwartet %d", freigaben, offen)
	}
}
