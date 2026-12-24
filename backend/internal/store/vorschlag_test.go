package store

import (
	"context"
	"reflect"
	"testing"

	"schul-orga/backend/internal/domain"
)

// Ein neuer Vorschlag ersetzt den alten und lässt stehen, was von Hand zugeteilt ist. Wer das
// Kollegium verlassen hat, blockiert nichts mehr.
func TestVorschlagUebernehmen(t *testing.T) {
	s, ctx := NewTestStore(t), context.Background()
	if err := s.SetzeKlassenzahl(ctx, "27/28", gruppe(5, "G", 2), false); err != nil {
		t.Fatal(err)
	}
	g1, g2 := klassenID(t, s, "27/28", "5g1"), klassenID(t, s, "27/28", "5g2")
	adl, bac, weg := lehrkraft(t, s, "adl@schule.test", "ADL"), lehrkraft(t, s, "bac@schule.test", "BAC"), lehrkraft(t, s, "weg@schule.test", "WEG")
	von := func(klasse int, fach string, wer int, herkunft string) domain.Zuteilung {
		return domain.Zuteilung{SchoolYear: "27/28", ClassID: klasse, SubjectID: fach, UserID: wer, Herkunft: herkunft}
	}
	for _, z := range []domain.Zuteilung{
		von(g1, "M", adl, domain.HerkunftHand), von(g2, "D", adl, domain.HerkunftVorschlag), von(g1, "E", weg, domain.HerkunftHand),
	} {
		if _, err := s.SaveZuteilung(ctx, z); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.DeleteLehrkraft(ctx, weg); err != nil {
		t.Fatal(err)
	}

	neu := []domain.Zuteilung{von(g1, "M", bac, ""), von(g2, "M", bac, ""), von(g1, "E", bac, "")}
	if err := s.VorschlagUebernehmen(ctx, "27/28", neu); err != nil {
		t.Fatal(err)
	}
	liste, err := s.GetZuteilungen(ctx, "27/28")
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, z := range liste {
		got[map[int]string{g1: "5g1", g2: "5g2"}[z.ClassID]+" "+z.SubjectID] = z.UserKuerzel + " " + z.Herkunft
	}
	want := map[string]string{"5g1 M": "ADL hand", "5g2 M": "BAC vorschlag", "5g1 E": "BAC vorschlag"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Zuteilungen %v, erwartet %v", got, want)
	}
}
