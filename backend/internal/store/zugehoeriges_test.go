package store

import (
	"context"
	"testing"

	"schul-orga/backend/internal/domain"
)

// Mehrere Anträge auf einmal geladen: Jeder bekommt seine eigenen Stellen, Anhänge und Ereignisse.
func TestGetTasksByIDs_JederSeines(t *testing.T) {
	s := NewTestStore(t)
	ctx := context.Background()
	soll := map[int]string{}
	for rolle, datei := range map[string]string{"Hausmeister": "plan.pdf", "Technik": "liste.pdf"} {
		id, err := s.CreateTaskWithAttachments(ctx, domain.Task{
			Title: rolle, Category: "Test", RequestorEmail: "lehrkraft@schule.test", Status: domain.StatusOpen,
		}, []int{hochladen(t, s, datei, "lehrkraft@schule.test")}, []domain.TaskApproval{stelle(rolle, domain.StatusPendingApproval)})
		pruefe(t, err)
		soll[id] = datei
	}
	ohne := antragMitStellen(t, s)

	ids := []int{ohne}
	for id := range soll {
		ids = append(ids, id)
	}
	antraege, err := s.GetTasksByIDs(ctx, ids)
	pruefe(t, err)
	if len(antraege) != 3 {
		t.Fatalf("%d Anträge, erwartet 3", len(antraege))
	}
	for _, a := range antraege {
		if got := anhangNamen(a.Attachments); got != soll[a.ID] {
			t.Errorf("%s: Anhänge %q, erwartet %q", a.Title, got, soll[a.ID])
		}
		if a.ID == ohne {
			if len(a.Approvals) != 0 || a.PendingApprovals != 0 {
				t.Errorf("ohne Stellen: %+v", a.Approvals)
			}
			continue
		}
		if len(a.Approvals) != 1 || a.Approvals[0].Role != a.Title || a.PendingApprovals != 1 || len(a.Verlauf) != 2 {
			t.Errorf("%s: Stellen %+v, %d Ereignisse", a.Title, a.Approvals, len(a.Verlauf))
		}
	}
}
