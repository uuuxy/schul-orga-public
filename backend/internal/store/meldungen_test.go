package store

import (
	"context"
	"strings"
	"testing"

	"schul-orga/backend/internal/domain"
)

func arten(offen []domain.Protokolleintrag) string {
	teile := make([]string, 0, len(offen))
	for _, p := range offen {
		teile = append(teile, strings.TrimSpace(string(p.Art)+" "+p.Stelle))
	}
	return strings.Join(teile, " | ")
}

// Jedes neue Ereignis öffnet seine Meldung in derselben Transaktion (Trigger, Migration 054); der
// Melder schließt sie. Mit dem Antrag verschwinden auch seine offenen Meldungen.
func TestOffeneMeldungen(t *testing.T) {
	s := NewTestStore(t)
	ctx := context.Background()
	id := antragMitStellen(t, s, stelle("Hausmeister", domain.StatusPendingApproval))

	offen, err := s.OffeneMeldungen(ctx, 10)
	pruefe(t, err)
	if got := arten(offen); got != "eingereicht | angefragt Hausmeister" || offen[0].TaskID != id || offen[0].Wer != "lehrkraft@schule.test" {
		t.Fatalf("offen: %s (%+v)", got, offen)
	}
	pruefe(t, s.Gemeldet(ctx, offen[0].Nr))
	pruefe(t, s.KommentarSchreiben(ctx, id, "", "Bitte die Liste", "sl@schule.test"))
	offen, err = s.OffeneMeldungen(ctx, 10)
	pruefe(t, err)
	if got := arten(offen); got != "angefragt Hausmeister | kommentar" || offen[1].Text != "Bitte die Liste" {
		t.Errorf("nach dem Melden und einem Kommentar: %s", got)
	}
	if offen, _ := s.OffeneMeldungen(ctx, 1); len(offen) != 1 {
		t.Errorf("höchstens 1 erwartet, %d geliefert", len(offen))
	}

	_, err = s.db.Exec("DELETE FROM tasks WHERE id = $1", id)
	pruefe(t, err)
	if offen, _ := s.OffeneMeldungen(ctx, 10); len(offen) != 0 {
		t.Errorf("nach dem Löschen noch offen: %s", arten(offen))
	}
}

// Links entstehen mit ihrer Mail: Danach gilt der neue, der alte nicht mehr.
func TestLinksMitDerMail(t *testing.T) {
	s := NewTestStore(t)
	ctx := context.Background()
	id := antragMitStellen(t, s, stelle("Hausmeister", domain.StatusPendingApproval))
	antrag, err := s.GetTaskByID(ctx, id)
	pruefe(t, err)

	pruefe(t, s.AnfrageLinkSetzen(ctx, antrag.Approvals[0].ID, "neuer-link"))
	if b, err := s.GetApprovalByToken(ctx, "neuer-link"); err != nil || b.Role != "Hausmeister" {
		t.Errorf("neuer Anfrage-Link: %+v, %v", b, err)
	}
	if _, err := s.GetApprovalByToken(ctx, "link-Hausmeister"); err == nil {
		t.Error("der alte Anfrage-Link gilt noch")
	}
	pruefe(t, s.StatusLinkSetzen(ctx, id, "status-link"))
	if a, err := s.GetTaskByTrackingToken(ctx, "status-link"); err != nil || a.ID != id {
		t.Errorf("Status-Link: %+v, %v", a, err)
	}
}
