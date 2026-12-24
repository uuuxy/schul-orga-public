package store

import (
	"context"
	"errors"
	"strings"
	"testing"

	"schul-orga/backend/internal/domain"
)

func kurszahl(fach string, kurse, leistungskurse, stunden int) domain.Kurszahl {
	return domain.Kurszahl{SubjectID: fach, Kurse: kurse, Leistungskurse: leistungskurse, Stunden: stunden}
}

func kurseIn(t *testing.T, s *Store, jahr string) string {
	t.Helper()
	return strings.Join(spalte(t, s.db, `
		SELECT k.subject_id || '=' || c.name || ':' || k.stunden FROM kurse k JOIN classes c ON c.id = k.class_id
		WHERE c.school_year = '`+jahr+`' ORDER BY c.grade_level, k.subject_id, c.name`), " ")
}

func TestSetzeKurse(t *testing.T) {
	s, ctx := NewTestStore(t), context.Background()
	q1 := domain.Kursjahrgang{Jahrgang: 12, Kurse: []domain.Kurszahl{kurszahl("D", 2, 1, 4), kurszahl("TUT", 1, 0, 1), kurszahl("KU", 0, 0, 2)}}
	pruefe(t, s.SetzeKurse(ctx, "26/27", q1, false))
	pruefe(t, s.SetzeKurse(ctx, "26/27", domain.Kursjahrgang{Jahrgang: 11, Kurse: []domain.Kurszahl{kurszahl("D", 1, 0, 3)}}, false))
	if got := kurseIn(t, s, "26/27"); got != "D=ET1:3 D=12GK1:4 D=12GK2:4 D=12LK1:5 TUT=12T1:1" {
		t.Fatalf("Kurse: %s", got)
	}
	if got := strings.Join(klassennamen(t, s, "26/27"), " "); got != "ET1 12GK1 12GK2 12LK1 12T1" {
		t.Fatalf("Spalten der Matrix: %s", got)
	}
	jahrgaenge, err := s.GetKursjahrgaenge(ctx, "26/27")
	pruefe(t, err)
	if tut, d := jahrgaenge[1].Kurse[0], jahrgaenge[1].Kurse[4]; len(jahrgaenge) != 3 || tut.Fach != "Tutorium" || tut.Kurse != 1 || d.Fach != "Deutsch" || d.Kurse != 2 || d.Leistungskurse != 1 {
		t.Fatalf("Q1/Q2: %+v", jahrgaenge[1])
	}

	// Ein Kurs mit Einträgen verschwindet nicht still, auch wenn seine Spalte für andere Fächer bleibt.
	fla := lehrkraft(t, s, "fla@schule.test", "FLA")
	zuteilen(t, s, "26/27", "12GK2", "D", fla)
	_, err = s.SaveWish(ctx, domain.Wish{UserID: fla, ClassID: klassenID(t, s, "26/27", "12GK1"), SubjectID: "D", SchoolYear: "26/27", Priority: 1})
	pruefe(t, err)
	weniger := domain.Kursjahrgang{Jahrgang: 12, Kurse: []domain.Kurszahl{kurszahl("D", 1, 0, 4), kurszahl("KU", 2, 0, 2)}}
	var belegt *KlassenBelegtError
	if err := s.SetzeKurse(ctx, "26/27", weniger, false); !errors.As(err, &belegt) || strings.Join(belegt.Klassen, ", ") != "Deutsch 12GK2" || belegt.Wuensche != 0 || belegt.Zuteilungen != 1 {
		t.Fatalf("erwartet eine Zuteilung in Deutsch 12GK2, kam %v (%+v)", err, belegt)
	}
	if got := kurseIn(t, s, "26/27"); !strings.Contains(got, "D=12GK2:4") {
		t.Fatalf("nach der Ablehnung darf sich nichts ändern, jetzt %s", got)
	}
	pruefe(t, s.SetzeKurse(ctx, "26/27", weniger, true))
	if got := kurseIn(t, s, "26/27"); got != "D=ET1:3 D=12GK1:4 KU=12GK1:2 KU=12GK2:2" {
		t.Fatalf("Kurse danach: %s", got)
	}
	if got := strings.Join(spalte(t, s.db, `SELECT 'Wunsch ' || c.name FROM wishes w JOIN classes c ON c.id = w.class_id
		UNION ALL SELECT 'Zuteilung ' || c.name FROM zuteilungen z JOIN classes c ON c.id = z.class_id`), " "); got != "Wunsch 12GK1" {
		t.Fatalf("nur der Wunsch im gebliebenen Kurs bleibt, da ist: %s", got)
	}

	// Alle Kurse streichen räumt auch die Spalten weg, andere Jahrgänge bleiben.
	pruefe(t, s.SetzeKurse(ctx, "26/27", domain.Kursjahrgang{Jahrgang: 12}, true))
	if got := strings.Join(klassennamen(t, s, "26/27"), " "); got != "ET1" {
		t.Fatalf("Spalten ohne Q1/Q2: %s", got)
	}
}

func TestSchreibeKlassenFort_Oberstufe(t *testing.T) {
	s, ctx := NewTestStore(t), context.Background()
	pruefe(t, s.SeedStundentafel(ctx))
	pruefe(t, s.SetzeKlassenzahl(ctx, "26/27", gruppe(9, "G", 1), false))
	for _, j := range []domain.Kursjahrgang{
		{Jahrgang: 11, Kurse: []domain.Kurszahl{kurszahl("D", 1, 0, 3)}},
		{Jahrgang: 12, Kurse: []domain.Kurszahl{kurszahl("D", 2, 1, 4), kurszahl("TUT", 1, 0, 1)}},
		{Jahrgang: 13, Kurse: []domain.Kurszahl{kurszahl("D", 5, 0, 4)}},
	} {
		pruefe(t, s.SetzeKurse(ctx, "26/27", j, false))
	}
	fla := lehrkraft(t, s, "fla@schule.test", "FLA")
	for _, spalte := range []string{"ET1", "12GK2", "12LK1", "13GK1"} {
		zuteilen(t, s, "26/27", spalte, "D", fla)
	}
	zuteilen(t, s, "26/27", "12T1", "TUT", fla)

	// Die Klassen des neuen Jahres stehen schon, Kurse fehlen noch: Die kommen trotzdem mit.
	pruefe(t, s.SetzeKlassenzahl(ctx, "27/28", gruppe(10, "G", 3), false))
	f, err := s.SchreibeKlassenFort(ctx, "26/27", "27/28", true)
	pruefe(t, err)
	// E-Phase und Q1/Q2 beginnen mit so vielen Kursen wie bisher, aus Q1/Q2 wird Q3/Q4.
	if got := kurseIn(t, s, "27/28"); got != "D=ET1:3 D=12GK1:4 D=12GK2:4 D=12LK1:5 TUT=12T1:1 D=13GK1:4 D=13GK2:4 D=13LK1:5 TUT=13T1:1" {
		t.Fatalf("Kurse im neuen Jahr: %s", got)
	}
	if f != (domain.Fortschreibung{SchoolYear: "27/28", Kurse: 9, Zuteilungen: 3, Ausgelassen: 2}) {
		t.Fatalf("Ergebnis %+v; 12GK2, 12LK1 und 12T1 laufen weiter, ET1 und 13GK1 enden", f)
	}
}
