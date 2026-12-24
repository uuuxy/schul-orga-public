package store

import (
	"context"
	"slices"
	"testing"
	"time"

	"schul-orga/backend/internal/domain"
)

// Der Hinweis „Diese Klasse hat schon etwas vor“ beim Stellen: am selben Tag alles, was eine der
// Klassen betrifft; um einen Schultermin herum auch ihre anderen Schultermine einer Woche.
func TestFindSimilarTasks(t *testing.T) {
	s := NewTestStore(t)
	ctx := context.Background()
	termin := time.Date(2027, time.March, 10, 0, 0, 0, 0, time.UTC)

	anlegen := func(titel, art, klasse string, abstand int, status domain.TaskStatus) {
		t.Helper()
		tag := termin.AddDate(0, 0, abstand)
		_, err := s.CreateTaskWithAttachments(ctx, domain.Task{
			Title: titel, RequestorEmail: "lehrkraft@schule.test", Class: klasse, TeacherCode: "LK",
			Category: art, Status: status, DueDate: &tag,
		}, nil, nil)
		pruefe(t, err)
	}
	anlegen("Ausflug eine Woche vorher", "Tagesexkursion", "7G1, 7G2", -7, domain.StatusApproved)
	anlegen("Raum am selben Tag", "Raumänderung", "7g1", 0, domain.StatusOpen)
	anlegen("Fest eine Woche später", "Veranstaltung", "7G1", 7, domain.StatusOpen)
	anlegen("Raum am Tag darauf", "Raumänderung", "7G1", 1, domain.StatusOpen)
	anlegen("Ausflug acht Tage später", "Tagesexkursion", "7G1", 8, domain.StatusOpen)
	anlegen("andere Klasse", "Tagesexkursion", "7G3", 0, domain.StatusOpen)
	anlegen("abgelehnt", "Tagesexkursion", "7G1", 0, domain.StatusRejected)
	anlegen("zurückgezogen", "Tagesexkursion", "7G1", 0, domain.StatusWithdrawn)

	for _, f := range []struct {
		art, klasse string
		want        []string
	}{
		{"Tagesexkursion", "7G1", []string{"Ausflug eine Woche vorher", "Raum am selben Tag", "Fest eine Woche später"}},
		{"Tagesexkursion", "7R1, 7G2", []string{"Ausflug eine Woche vorher"}},
		{"Raumänderung", "7G1", []string{"Raum am selben Tag"}},
		{"Mitteilung an die Planung", "", []string{}},
	} {
		gefunden, err := s.FindSimilarTasks(ctx, domain.Task{Category: f.art, Class: f.klasse, DueDate: &termin})
		pruefe(t, err)
		titel := []string{}
		for _, a := range gefunden {
			titel = append(titel, a.Title)
		}
		if !slices.Equal(titel, f.want) {
			t.Errorf("%s, %s: %v, erwartet %v", f.art, f.klasse, titel, f.want)
		}
	}
}
