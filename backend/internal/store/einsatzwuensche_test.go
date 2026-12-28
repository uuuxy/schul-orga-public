package store

import (
	"context"
	"strings"
	"testing"

	"schul-orga/backend/internal/domain"
)

// Was eine Lehrkraft außer ihren Wünschen angibt: Der Assistent liest es für sie selbst, die
// Schulleitung für das ganze Kollegium samt Fächern. Entfernte fehlen, ohne Adresse ist dabei.
func TestEinsatzwuensche(t *testing.T) {
	s, ctx := NewTestStore(t), context.Background()
	mue, web := lehrkraft(t, s, "mueller@schule.test", "MUE"), lehrkraft(t, s, "weber@schule.test", "WEB")
	if _, err := s.FaecherImportieren(ctx, []domain.Fachzuordnung{{Kuerzel: "ABC", FachID: "M"}, {Kuerzel: "MUE", FachID: "M"}, {Kuerzel: "MUE", FachID: "D"}}); err != nil {
		t.Fatal(err)
	}
	pruefe(t, s.DeleteLehrkraft(ctx, lehrkraft(t, s, "weg@schule.test", "WEG")))

	deputat := 25.5
	sonstiges := domain.Sonstiges{Klassenleitung: "Neu", AGs: "Schach", Aufsichten: "nicht montags", Stundenplan: "freitags frei", Hinweis: "bitte nicht die 7b"}
	pruefe(t, s.SaveMeineStunden(ctx, mue, "26/27", domain.LehrkraftStunden{Deputat: &deputat, Reduzierung: 2, Grund: "Personalrat"}))
	pruefe(t, s.SaveMeinSonstiges(ctx, mue, "26/27", sonstiges))
	pruefe(t, s.SaveMeinSonstiges(ctx, web, "25/26", domain.Sonstiges{AGs: "Chor"}))
	_, err := s.MarkiereAbgegeben(ctx, mue, "26/27")
	pruefe(t, err)

	alle, err := s.GetPlanungslehrkraefte(ctx, "26/27")
	pruefe(t, err)
	if len(alle) != 3 || alle[0].Kuerzel != "ABC" || alle[1].Kuerzel != "MUE" || alle[2].Kuerzel != "WEB" {
		t.Fatalf("Kollegium: %+v, erwartet ABC, MUE, WEB", alle)
	}
	if abc := alle[0]; abc.Email != "" || strings.Join(abc.Faecher, ",") != "Mathematik" || abc.Deputat != nil || abc.AbgegebenAm != nil {
		t.Errorf("ABC aus dem Import: %+v", abc)
	}
	if m := alle[1]; strings.Join(m.Faecher, ",") != "Deutsch,Mathematik" || m.Deputat == nil || *m.Deputat != deputat || m.Reduzierung != 2 ||
		m.Grund != "Personalrat" || m.Sonstiges != sonstiges || m.AbgegebenAm == nil {
		t.Errorf("MUE: %+v", m)
	}
	if w := alle[2]; w.AGs != "" || len(w.Faecher) != 0 {
		t.Errorf("WEB hat nur im Vorjahr etwas angegeben: %+v", w)
	}
	if meine, err := s.GetMeineEinsatzwuensche(ctx, mue, "26/27"); err != nil || meine.Sonstiges != sonstiges {
		t.Errorf("eigene Angaben: %+v %v", meine, err)
	}
	if ohne, err := s.GetMeineEinsatzwuensche(ctx, web, "26/27"); err != nil || ohne != (domain.Einsatzwuensche{}) {
		t.Errorf("ohne Angaben im Schuljahr: %+v %v", ohne, err)
	}
}
