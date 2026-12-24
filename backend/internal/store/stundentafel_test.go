package store

// Die Schulleitung ändert die Stunden der Klassen. Das gilt ab dem Schuljahr, für das sie plant: Das
// laufende rechnet weiter wie bisher, die folgenden übernehmen es.

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/pressly/goose/v3"

	"schul-orga/backend/internal/domain"
)

// stundenVon liest, was GetKlassengruppen für eine Klasse meldet, nur die Fächer mit Stunden.
func stundenVon(t *testing.T, s *Store, jahr string, jahrgang int, zweig string) string {
	t.Helper()
	gruppen, err := s.GetKlassengruppen(context.Background(), jahr)
	pruefe(t, err)
	i := slices.IndexFunc(gruppen, func(g domain.Klassengruppe) bool { return g.Jahrgang == jahrgang && g.Zweig == zweig })
	if i < 0 {
		t.Fatalf("%s: keine Klassen im Jahrgang %d%s", jahr, jahrgang, zweig)
	}
	teile := []string{}
	for _, f := range gruppen[i].Stunden {
		if f.Stunden > 0 {
			teile = append(teile, fmt.Sprintf("%s%d", f.SubjectID, f.Stunden))
		}
	}
	slices.Sort(teile)
	return strings.Join(teile, " ")
}

func TestStundentafel_GiltAbDemSchuljahr(t *testing.T) {
	s, ctx := NewTestStore(t), context.Background()
	if _, err := s.db.Exec(`INSERT INTO curriculum_hours (branch, grade, subject_id, hours_per_week)
		VALUES ('G', 5, 'D', 4), ('G', 5, 'MU', 2), ('R', 5, 'D', 5)`); err != nil {
		t.Fatal(err)
	}
	jahre := []string{"26/27", "27/28", "28/29"}
	for _, jahr := range jahre {
		pruefe(t, s.SetzeKlassenzahl(ctx, jahr, gruppe(5, "G", 1), false)) // ohne Stunden: ändert keine
		pruefe(t, s.SetzeKlassenzahl(ctx, jahr, gruppe(5, "R", 1), false))
	}
	aendern := func(jahr string, stunden ...domain.Fachstunden) {
		k := gruppe(5, "G", 1)
		k.Stunden = stunden
		pruefe(t, s.SetzeKlassenzahl(ctx, jahr, k, false))
	}
	erwarte := func(was string, soll ...string) {
		t.Helper()
		for i, jahr := range jahre {
			if got := stundenVon(t, s, jahr, 5, "G"); got != soll[i] {
				t.Errorf("%s: %s hat %q, erwartet %q", was, jahr, got, soll[i])
			}
		}
	}
	erwarte("Vorgabe", "D4 MU2", "D4 MU2", "D4 MU2")
	// Musik fällt weg, Kunst kommt dazu.
	aendern("27/28", domain.Fachstunden{SubjectID: "D", Stunden: 5}, domain.Fachstunden{SubjectID: "MU"}, domain.Fachstunden{SubjectID: "KU", Stunden: 1})
	erwarte("ab 27/28", "D4 MU2", "D5 KU1", "D5 KU1")
	aendern("28/29", domain.Fachstunden{SubjectID: "D", Stunden: 6})
	aendern("27/28", domain.Fachstunden{SubjectID: "D", Stunden: 3})
	erwarte("jedes Jahr mit eigener Tafel behält sie", "D4 MU2", "D3", "D6")
	if got := stundenVon(t, s, "28/29", 5, "R"); got != "D5" {
		t.Errorf("ein anderer Zweig behält seine Stunden, hat %q", got)
	}

	// Die Matrix rechnet mit denselben Zahlen.
	daten, err := s.GetMatrixData(ctx, "27/28")
	pruefe(t, err)
	if want := []domain.CurriculumHour{{Grade: 5, Branch: "G", SubjectID: "D", HoursPerWeek: 3}, {Grade: 5, Branch: "R", SubjectID: "D", HoursPerWeek: 5}}; len(daten.CurriculumHours) != 2 ||
		!slices.Contains(daten.CurriculumHours, want[0]) || !slices.Contains(daten.CurriculumHours, want[1]) {
		t.Errorf("Matrix %+v, erwartet %+v", daten.CurriculumHours, want)
	}

	// Zurück auf 069 bleibt die Vorgabe übrig, und nur sie.
	pruefe(t, goose.DownTo(s.db, "migrations_pg", 69))
	pruefe(t, goose.UpTo(s.db, "migrations_pg", 70))
	erwarte("nur noch die Vorgabe", "D4 MU2", "D4 MU2", "D4 MU2")
}

// Beim Fortschreiben kommt eine Zuteilung nur mit, wenn das neue Jahr das Fach dort noch hat.
func TestSchreibeKlassenFort_NachDerNeuenStundentafel(t *testing.T) {
	s, ctx := NewTestStore(t), context.Background()
	pruefe(t, s.SeedStundentafel(ctx))
	pruefe(t, s.SetzeKlassenzahl(ctx, "26/27", gruppe(7, "R", 1), false))
	fla := lehrkraft(t, s, "fla@schule.test", "FLA")
	zuteilen(t, s, "26/27", "7r1", "D", fla)
	zuteilen(t, s, "26/27", "7r1", "MU", fla)
	ohneMusik := gruppe(8, "R", 0)
	ohneMusik.Stunden = []domain.Fachstunden{{SubjectID: "D", Stunden: 4}}
	pruefe(t, s.SetzeKlassenzahl(ctx, "27/28", ohneMusik, false))
	f, err := s.SchreibeKlassenFort(ctx, "26/27", "27/28", true)
	pruefe(t, err)
	if f.Zuteilungen != 1 || f.Ausgelassen != 1 {
		t.Errorf("Deutsch geht mit, Musik gibt es in 8r nicht mehr: %+v", f)
	}
}
