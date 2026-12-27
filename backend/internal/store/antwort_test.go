package store

// Die Antwort einer Stelle gegen die echte Datenbank: Ihr Link gilt nach der Antwort weiter, sie
// kann ihre Antwort bis zur Entscheidung ändern, und jede Änderung steht im Verlauf.

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"schul-orga/backend/internal/domain"
)

// Vorher verbrauchte die Antwort den Link: Die Stelle sah den Antrag danach nicht mehr und
// konnte einen Einwand nicht zurücknehmen.
func TestAntwort_LinkGiltWeiterUndAntwortLaesstSichAendern(t *testing.T) {
	s := NewTestStore(t)
	ctx := context.Background()
	id := antragMitStellen(t, s, stelle("Hausmeister", domain.StatusPendingApproval))

	pruefe(t, antwortZumLink(s, ctx, "link-Hausmeister", domain.StatusRejected, "Halle belegt"))
	erwarteStand(t, s, id, domain.StatusOpen, "nach dem Einwand")
	pruefe(t, antwortZumLink(s, ctx, "link-Hausmeister", domain.StatusApproved, "Halle ist doch frei"))

	a, err := s.GetApprovalByToken(ctx, "link-Hausmeister")
	if err != nil || a.Status != domain.StatusApproved || a.Comment != "Halle ist doch frei" || a.ResolvedAt == nil {
		t.Fatalf("Beteiligung über den Link nach der Antwort: %+v %v", a, err)
	}
	erwartet := "eingereicht (lehrkraft@schule.test) | angefragt Hausmeister" +
		" | einwand Hausmeister: Halle belegt (hausmeister@schule.test)" +
		" | zugestimmt Hausmeister: Halle ist doch frei (hausmeister@schule.test)"
	if got := verlaufAls(verlaufVon(t, s, id)); got != erwartet {
		t.Errorf("Verlauf:\n%s\nerwartet:\n%s", got, erwartet)
	}
}

// Ein doppelter Klick ändert nichts und schreibt nichts.
func TestAntwort_DieselbeNochEinmal(t *testing.T) {
	s := NewTestStore(t)
	ctx := context.Background()
	id := antragMitStellen(t, s, stelle("Technik", domain.StatusPendingApproval))
	pruefe(t, antwortZumLink(s, ctx, "link-Technik", domain.StatusApproved, "passt"))
	if err := antwortZumLink(s, ctx, "link-Technik", domain.StatusApproved, "passt"); !errors.Is(err, domain.ErrUnveraendert) {
		t.Errorf("dieselbe Antwort noch einmal: %v, erwartet ErrUnveraendert", err)
	}
	if n := len(verlaufVon(t, s, id)); n != 3 {
		t.Errorf("%d Einträge im Verlauf, erwartet 3", n)
	}
}

// Wer den Antrag nur zur Kenntnis bekommt, antwortet nicht; nach der Entscheidung niemand mehr.
func TestAntwort_NichtZurKenntnisUndNichtNachDerEntscheidung(t *testing.T) {
	s := NewTestStore(t)
	ctx := context.Background()
	id := antragMitStellen(t, s, stelle("Presse", domain.StatusNotified), stelle("Technik", domain.StatusPendingApproval))
	if err := antwortZumLink(s, ctx, "link-Presse", domain.StatusApproved, ""); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("Antwort der Presse: %v, erwartet sql.ErrNoRows", err)
	}
	pruefe(t, antwortZumLink(s, ctx, "link-Technik", domain.StatusApproved, ""))
	pruefe(t, s.UpdateTaskStatus(ctx, id, domain.StatusOpen, domain.StatusApproved, "", "sl@schule.test"))
	if err := antwortZumLink(s, ctx, "link-Technik", domain.StatusRejected, "doch nicht"); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("Antwort nach der Entscheidung: %v, erwartet sql.ErrNoRows", err)
	}
	if _, err := s.GetApprovalByToken(ctx, "link-Technik"); err != nil {
		t.Errorf("Link nach der Entscheidung: %v", err)
	}
}
