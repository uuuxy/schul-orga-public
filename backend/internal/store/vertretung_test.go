package store

import (
	"context"
	"testing"

	"schul-orga/backend/internal/domain"
)

// Eine Stelle mit Person und Vertretung (Migration 056): Die Abteilung speichert beide, die
// Vertretung findet den Antrag unter „Meine Freigaben“, und antwortet sie, steht sie im Verlauf.
func TestVertretung(t *testing.T) {
	s := NewTestStore(t)
	ctx := context.Background()
	pruefe(t, s.UpdateDepartment(ctx, domain.Department{ID: "role_hausmeister", Name: "Hausmeister",
		ManagerEmail: "hausmeister@schule.test", Vertretung: "vertretung@schule.test", ZurKenntnis: true}, "sl@schule.test"))
	d, err := s.GetDepartmentByID(ctx, "role_hausmeister")
	pruefe(t, err)
	if d.Vertretung != "vertretung@schule.test" || !d.ZurKenntnis || d.Art != "stelle" {
		t.Errorf("Abteilung: %+v", d)
	}

	hausmeister := stelle("Hausmeister", domain.StatusPendingApproval)
	hausmeister.Vertretung = "Vertretung@schule.test"
	id := antragMitStellen(t, s, hausmeister)
	freigaben, err := s.MeineFreigaben(ctx, "vertretung@SCHULE.test", 10)
	pruefe(t, err)
	if len(freigaben) != 1 || freigaben[0].Antrag.ID != id || freigaben[0].Beteiligung.Vertretung != "Vertretung@schule.test" {
		t.Fatalf("Meine Freigaben der Vertretung: %+v", freigaben)
	}
	pruefe(t, s.AntwortZurBeteiligung(ctx, freigaben[0].Beteiligung.ID, domain.StatusApproved, "", "vertretung@schule.test"))
	if got := verlaufAls(verlaufVon(t, s, id)); got != "eingereicht (lehrkraft@schule.test) | angefragt Hausmeister | zugestimmt Hausmeister (vertretung@schule.test)" {
		t.Errorf("Verlauf: %s", got)
	}
}
