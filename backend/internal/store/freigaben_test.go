package store

// „Meine Freigaben“ gegen die echte Datenbank: Eine Stelle sieht angemeldet alle Anträge, an
// denen ihre Adresse beteiligt ist, und antwortet dort auch, wenn ihr Link abgelaufen ist.

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"schul-orga/backend/internal/domain"
)

func TestMeineFreigaben(t *testing.T) {
	s := NewTestStore(t)
	ctx := context.Background()
	erster := antragMitStellen(t, s, stelle("Hausmeister", domain.StatusPendingApproval))
	zweiter := antragMitStellen(t, s, stelle("Hausmeister", domain.StatusPendingApproval), stelle("Technik", domain.StatusPendingApproval))
	pruefe(t, antwortZumLink(s, ctx, "link-Technik", domain.StatusApproved, ""))

	freigaben, err := s.MeineFreigaben(ctx, "HAUSMEISTER@schule.test", 50)
	pruefe(t, err)
	if len(freigaben) != 2 || freigaben[0].Antrag.ID != zweiter || freigaben[1].Antrag.ID != erster {
		t.Fatalf("Freigaben: %+v", freigaben)
	}
	f := freigaben[0]
	if f.Beteiligung.Role != "Hausmeister" || f.Beteiligung.Status != domain.StatusPendingApproval || len(f.Antrag.Verlauf) != 4 {
		t.Errorf("Beteiligung %+v, Verlauf %v", f.Beteiligung, verlaufAls(f.Antrag.Verlauf))
	}
}

// Angemeldet gilt keine Frist: Vorher war der Antrag mit dem Link verloren. Nach der Entscheidung
// nimmt der Store keine Antwort mehr an, auch wenn sie bis hierher käme.
func TestAntwortZurBeteiligung(t *testing.T) {
	s := NewTestStore(t)
	ctx := context.Background()
	id := antragMitStellen(t, s, stelle("Hausmeister", domain.StatusPendingApproval))
	_, err := s.db.Exec("UPDATE task_approvals SET expires_at = NOW() - INTERVAL '1 day' WHERE task_id = $1", id)
	pruefe(t, err)
	freigaben, err := s.MeineFreigaben(ctx, "hausmeister@schule.test", 50)
	pruefe(t, err)
	beteiligung := freigaben[0].Beteiligung.ID

	pruefe(t, s.AntwortZurBeteiligung(ctx, beteiligung, domain.StatusRejected, "Halle belegt", ""))
	if got := verlaufAls(verlaufVon(t, s, id)); got != "eingereicht (lehrkraft@schule.test) | angefragt Hausmeister | einwand Hausmeister: Halle belegt (hausmeister@schule.test)" {
		t.Errorf("Verlauf: %s", got)
	}
	pruefe(t, s.UpdateTaskStatus(ctx, id, domain.StatusOpen, domain.StatusApproved, "", "leitung@schule.test"))
	if err := s.AntwortZurBeteiligung(ctx, beteiligung, domain.StatusApproved, "", ""); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("Antwort nach der Entscheidung: %v, erwartet sql.ErrNoRows", err)
	}
}
