package store

import (
	"context"
	"slices"
	"testing"
	"time"

	"schul-orga/backend/internal/domain"
)

// antragIn legt einen offenen Antrag der Kategorie an, Termin in einer Woche.
func antragIn(t *testing.T, s *Store, kategorie string) int {
	t.Helper()
	termin := time.Now().AddDate(0, 0, 7)
	id, err := s.CreateTaskWithAttachments(context.Background(), domain.Task{
		Title: "Antrag " + kategorie, RequestorEmail: "lehrkraft@schule.test", Class: "7a",
		TeacherCode: "LK", Category: kategorie, Status: domain.StatusOpen, DueDate: &termin,
	}, nil, nil)
	pruefe(t, err)
	return id
}

func schultermine(t *testing.T, s *Store) []int {
	t.Helper()
	ergebnis, err := s.GetTasksPaginated(context.Background(), domain.TaskFilter{NurSchultermine: true, SkipCounts: true}, 1, 100)
	pruefe(t, err)
	ids := []int{}
	for _, a := range ergebnis.Data {
		ids = append(ids, a.ID)
	}
	slices.Sort(ids)
	return ids
}

// Schultermine je Kategorie (Migration 057): vorbelegt wie der frühere feste Export, der Schalter
// in den Einstellungen entscheidet, welche Anträge der Filter liefert.
func TestSchultermineJeKategorie(t *testing.T) {
	s := NewTestStore(t)
	ctx := context.Background()

	kategorien, err := s.GetCategories(ctx)
	pruefe(t, err)
	vorbelegt := []string{}
	for _, k := range kategorien {
		if k.Schultermin {
			vorbelegt = append(vorbelegt, k.Name)
		}
	}
	slices.Sort(vorbelegt)
	if !slices.Equal(vorbelegt, []string{"Tagesexkursion", "Veranstaltung", "Weihnachtsfeier"}) {
		t.Errorf("vorbelegt: %v", vorbelegt)
	}

	ausflug := antragIn(t, s, "Tagesexkursion")
	antragIn(t, s, "Sonstiges")
	pruefe(t, s.CreateCategory(ctx, domain.Category{Name: "Elternabend", Color: "#4285F4", Schultermin: true}))
	elternabend := antragIn(t, s, "Elternabend")
	if got := schultermine(t, s); !slices.Equal(got, []int{ausflug, elternabend}) {
		t.Errorf("Schultermine: %v, erwartet %v", got, []int{ausflug, elternabend})
	}

	var id int
	pruefe(t, s.db.QueryRow("SELECT id FROM categories WHERE name = 'Elternabend'").Scan(&id))
	pruefe(t, s.UpdateCategory(ctx, domain.Category{ID: id, Name: "Elternabend", Color: "#4285F4"}))
	if got := schultermine(t, s); !slices.Equal(got, []int{ausflug}) {
		t.Errorf("nach dem Ausschalten: %v, erwartet nur %d", got, ausflug)
	}
}

// „Mein Zweig“ und „Termine nach Zweig“: was stattfindet oder noch nicht entschieden ist, im
// Zeitraum. Vorher standen dort auch abgelehnte Anträge, ohne Hinweis, und genehmigte
// verschwanden, sobald sie jemand ins Archiv legte.
func TestSchultermine(t *testing.T) {
	s := NewTestStore(t)
	ctx := context.Background()
	antrag := func(titel, klasse, datum, status string, archiviert bool) {
		termin, err := time.Parse(time.DateOnly, datum)
		pruefe(t, err)
		id, err := s.CreateTaskWithAttachments(ctx, domain.Task{
			Title: titel, RequestorEmail: "lehrkraft@schule.test", Class: klasse, TeacherCode: "MUE",
			Category: "Tagesexkursion", Status: domain.StatusOpen, DueDate: &termin,
			Details: `{"companions":"WEB, frei"}`, InternalNotes: "nur intern",
		}, nil, nil)
		pruefe(t, err)
		_, err = s.db.Exec("UPDATE tasks SET status = $1, archived_at = CASE WHEN $2 THEN NOW() END WHERE id = $3", status, archiviert, id)
		pruefe(t, err)
	}
	antrag("davor", "5a", "2027-02-28", "Approved", false)
	antrag("genehmigt im Archiv", "5a, 7G1", "2027-03-01", "Approved", true)
	antrag("in Abstimmung", domain.KlasseGanzeSchule, "2027-03-02", "PendingApproval", false)
	antrag("abgelehnt", "5a", "2027-03-03", "Rejected", false)
	antrag("zurückgezogen", "5a", "2027-03-04", "Withdrawn", true)
	antrag("letzter Tag", "Q1", "2027-03-31", "Open", false)
	antrag("danach", "5a", "2027-04-01", "Approved", false)
	antragIn(t, s, "Sonstiges")

	titel := func(von, bis string) []string {
		termine, err := s.Schultermine(ctx, von, bis)
		pruefe(t, err)
		namen := []string{}
		for _, termin := range termine {
			namen = append(namen, termin.Title)
		}
		return namen
	}
	if got := titel("2027-03-01", "2027-03-31"); !slices.Equal(got, []string{"genehmigt im Archiv", "in Abstimmung", "letzter Tag"}) {
		t.Errorf("März: %v", got)
	}
	if got := titel("2027-03-31", ""); !slices.Equal(got, []string{"letzter Tag", "danach"}) {
		t.Errorf("ohne Ende: %v", got)
	}

	// Der Kalender der Schulleitung zeigt auch, was kein Schultermin ist.
	kalender, err := s.Termine(ctx, time.Now().Format(time.DateOnly), time.Now().AddDate(0, 0, 14).Format(time.DateOnly))
	pruefe(t, err)
	if len(kalender) != 1 || kalender[0].Category != "Sonstiges" {
		t.Errorf("Kalender: %+v, erwartet den Antrag „Sonstiges“ in einer Woche", kalender)
	}

	termine, err := s.Schultermine(ctx, "2027-03-01", "2027-03-02")
	pruefe(t, err)
	if schulweit := termine[1]; schulweit.Class != "" || !schulweit.Betrifft(nil) {
		t.Errorf("Eine Veranstaltung ohne Klassen betrifft die ganze Schule: %+v", schulweit)
	}
	erster := termine[0]
	if erster.TeacherCode != "MUE" || erster.Begleitung != "WEB, frei" || !slices.Equal(erster.Zweige, []string{"unterstufe", "gymnasium"}) {
		t.Errorf("Angaben: %+v", erster)
	}
}
