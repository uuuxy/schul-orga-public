package store

import (
	"context"
	"strings"
	"testing"

	"schul-orga/backend/internal/domain"
)

// stellenAls: die Stellen an einem Antrag als „Rolle Stand“, in der Reihenfolge der Oberfläche.
func stellenAls(t *testing.T, s *Store, id int) string {
	t.Helper()
	antrag, err := s.GetTaskByID(context.Background(), id)
	pruefe(t, err)
	teile := []string{}
	for _, b := range antrag.Approvals {
		teile = append(teile, b.Role+" "+string(b.Status))
	}
	return strings.Join(teile, ", ")
}

// Aus der 7G1 wird die 7R1: Die Leitung des alten Zweigs ist nicht mehr gefragt, die des neuen schon.
// Das steht im Verlauf, und der Antrag wartet auf die Neue.
func TestUpdateTask_StellenWechselnMit(t *testing.T) {
	s := NewTestStore(t)
	ctx := context.Background()
	id := antragMitStellen(t, s, stelle("Gymnasium", domain.StatusPendingApproval))
	lk, fassung := "lehrkraft@schule.test", 0
	aendern := func(klasse string, weg string, dazu domain.TaskApproval) {
		t.Helper()
		dazu.TaskID = id
		pruefe(t, s.UpdateTask(ctx, domain.Task{ID: id, Title: "Tagesexkursion", Class: klasse, Fassung: fassung}, nil,
			domain.Stellenwechsel{Weg: []string{weg}, Dazu: []domain.TaskApproval{dazu}}, domain.Ereignis{Wer: lk, Text: "Klasse"}))
		fassung++
	}

	aendern("7R1", "Gymnasium", stelle("Realschule", domain.StatusPendingApproval))
	if got := stellenAls(t, s, id); got != "Realschule PendingApproval" {
		t.Errorf("Stellen: %s", got)
	}
	erwarteStand(t, s, id, domain.StatusPendingApproval, "wartet auf die neue Zweigleitung")
	if _, err := s.GetApprovalByToken(ctx, "link-Gymnasium"); err == nil {
		t.Error("der Link der alten Zweigleitung gilt noch")
	}

	// Wer schon geantwortet hat, bleibt mit seiner Antwort dabei.
	antworten(t, s, "Realschule", domain.StatusApproved)
	erwarteStand(t, s, id, domain.StatusOpen, "alle haben geantwortet")
	aendern("7H1", "Realschule", stelle("Hauptschule", domain.StatusPendingApproval))
	if got := stellenAls(t, s, id); got != "Realschule Approved, Hauptschule PendingApproval" {
		t.Errorf("Stellen: %s", got)
	}
	erwarteStand(t, s, id, domain.StatusPendingApproval, "wartet auf die Hauptschule")

	erwartet := "eingereicht (lehrkraft@schule.test) | angefragt Gymnasium" +
		" | geaendert: Klasse (lehrkraft@schule.test) | stelle_entfernt Gymnasium (lehrkraft@schule.test) | angefragt Realschule (lehrkraft@schule.test)" +
		" | zugestimmt Realschule (realschule@schule.test) | geaendert: Klasse (lehrkraft@schule.test) | angefragt Hauptschule (lehrkraft@schule.test)"
	if got := verlaufAls(verlaufVon(t, s, id)); got != erwartet {
		t.Errorf("Verlauf:\n%s\nerwartet:\n%s", got, erwartet)
	}
}

// Fällt die letzte offene Stelle weg, wartet der Antrag auf niemanden mehr.
func TestUpdateTask_OhneOffeneStelleZurEntscheidung(t *testing.T) {
	s := NewTestStore(t)
	id := antragMitStellen(t, s, stelle("Gymnasium", domain.StatusPendingApproval), stelle("Presse", domain.StatusNotified))
	pruefe(t, s.UpdateTask(context.Background(), domain.Task{ID: id, Title: "Konzert", Class: "7R1"}, nil,
		domain.Stellenwechsel{Weg: []string{"Gymnasium", "Presse", "nie dabei"}}, domain.Ereignis{Text: "Klasse"}))
	if got := stellenAls(t, s, id); got != "" {
		t.Errorf("Stellen: %s", got)
	}
	erwarteStand(t, s, id, domain.StatusOpen, "niemand mehr gefragt")
	if got := verlaufAls(verlaufVon(t, s, id)); !strings.HasSuffix(got, "geaendert: Klasse | stelle_entfernt Gymnasium | stelle_entfernt Presse") {
		t.Errorf("Verlauf: %s", got)
	}
}
