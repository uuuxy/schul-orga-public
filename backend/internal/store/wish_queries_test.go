package store

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"schul-orga/backend/internal/domain"
)

// Je Zelle ein Wunsch: Ein zweiter ändert die Stufe. Löschen geht nur beim eigenen und nur in dem
// Schuljahr, dessen Abfrage der Handler geprüft hat. Wer das Kollegium verlässt, wünscht nicht mehr mit.
func TestWuensche(t *testing.T) {
	s, ctx := NewTestStore(t), context.Background()
	pruefe(t, s.SetzeKlassenzahl(ctx, "26/27", gruppe(5, "G", 1), false))
	fla, web := lehrkraft(t, s, "fla@schule.test", "FLA"), lehrkraft(t, s, "web@schule.test", "WEB")
	klasse := klassenID(t, s, "26/27", "5g1")
	wuensche := func(wer, stufe int) domain.Wish {
		w, err := s.SaveWish(ctx, domain.Wish{UserID: wer, ClassID: klasse, SubjectID: "M", Priority: stufe, SchoolYear: "26/27"})
		pruefe(t, err)
		return w
	}
	erster, zweiter := wuensche(fla, 1), wuensche(fla, 3)
	wuensche(web, 2)
	if erster.ID != zweiter.ID || zweiter != (domain.Wish{ID: erster.ID, UserID: fla, UserKuerzel: "FLA", ClassID: klasse, SubjectID: "M", Priority: 3, SchoolYear: "26/27"}) {
		t.Fatalf("geändert: %+v nach %+v", zweiter, erster)
	}
	for name, versuch := range map[string]error{
		"fremder Wunsch":     s.DeleteWish(ctx, erster.ID, web, "26/27"),
		"anderes Schuljahr":  s.DeleteWish(ctx, erster.ID, fla, "25/26"),
		"Wunsch ohne Klasse": s.DeleteWish(ctx, 0, fla, "26/27"),
	} {
		if !errors.Is(versuch, sql.ErrNoRows) {
			t.Errorf("%s gelöscht: %v", name, versuch)
		}
	}
	pruefe(t, s.DeleteLehrkraft(ctx, web))
	if liste, err := s.GetWishes(ctx, "26/27"); err != nil || len(liste) != 1 || liste[0].UserKuerzel != "FLA" {
		t.Errorf("Wünsche ohne WEB: %+v %v", liste, err)
	}
	pruefe(t, s.DeleteWish(ctx, erster.ID, fla, "26/27"))
}

// Aufgehoben wird das vorige Schuljahr und alles danach.
func TestLoescheAltePlanung(t *testing.T) {
	s, ctx := NewTestStore(t), context.Background()
	fla := lehrkraft(t, s, "fla@schule.test", "FLA")
	for _, jahr := range []string{"24/25", "25/26", "26/27"} {
		pruefe(t, s.SetzeKlassenzahl(ctx, jahr, gruppe(5, "G", 1), false))
		_, err := s.SaveWish(ctx, domain.Wish{UserID: fla, ClassID: klassenID(t, s, jahr, "5g1"), SubjectID: "M", Priority: 1, SchoolYear: jahr})
		pruefe(t, err)
		zuteilen(t, s, jahr, "5g1", "M", fla)
		pruefe(t, s.SaveMeinSonstiges(ctx, fla, jahr, domain.Sonstiges{AGs: "Schach"}))
	}
	if n, err := s.LoescheAltePlanung(ctx, "25/26"); err != nil || n != 3 {
		t.Fatalf("gelöscht: %d %v, erwartet Wunsch, Zuteilung und Angaben aus 24/25", n, err)
	}
	for tabelle, soll := range map[string]int{"wishes": 2, "zuteilungen": 2, "einsatzwuensche": 2} {
		if rest := spalte(t, s.db, `SELECT school_year FROM `+tabelle); len(rest) != soll {
			t.Errorf("%s: %v", tabelle, rest)
		}
	}
}
