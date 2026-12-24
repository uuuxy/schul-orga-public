package store

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"schul-orga/backend/internal/domain"
)

func gruppe(jahrgang int, zweig string, anzahl int) domain.Klassenzahl {
	return domain.Klassenzahl{Klassengruppe: domain.Klassengruppe{Jahrgang: jahrgang, Zweig: zweig}, Anzahl: anzahl}
}

func klassennamen(t *testing.T, s *Store, jahr string) []string {
	t.Helper()
	klassen, err := s.GetKlassen(context.Background(), jahr)
	if err != nil {
		t.Fatal(err)
	}
	namen := []string{}
	for _, k := range klassen {
		namen = append(namen, k.Name)
	}
	return namen
}

func klassenID(t *testing.T, s *Store, jahr, name string) int {
	t.Helper()
	var id int
	if err := s.db.QueryRow(`SELECT id FROM classes WHERE school_year = $1 AND name = $2`, jahr, name).Scan(&id); err != nil {
		t.Fatalf("Klasse %s im Jahr %s: %v", name, jahr, err)
	}
	return id
}

func lehrkraft(t *testing.T, s *Store, email, kuerzel string) int {
	t.Helper()
	var id int
	if err := s.db.QueryRow(`INSERT INTO users (email, kuerzel) VALUES ($1, $2) RETURNING id`, email, kuerzel).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func zuteilen(t *testing.T, s *Store, jahr, klasse, fach string, userID int) {
	t.Helper()
	_, err := s.SaveZuteilung(context.Background(), domain.Zuteilung{
		SchoolYear: jahr, ClassID: klassenID(t, s, jahr, klasse), SubjectID: fach, UserID: userID, Herkunft: domain.HerkunftVorschlag})
	if err != nil {
		t.Fatal(err)
	}
}

func TestSetzeKlassenzahl(t *testing.T) {
	s, ctx := NewTestStore(t), context.Background()
	setze := func(jahr string, k domain.Klassenzahl, trotzdem bool) error {
		return s.SetzeKlassenzahl(ctx, jahr, k, trotzdem)
	}
	for _, k := range []domain.Klassenzahl{gruppe(5, "G", 11), gruppe(5, "F", 2), gruppe(10, "R", 1)} {
		if err := setze("26/27", k, false); err != nil {
			t.Fatal(err)
		}
	}
	soll := []string{"5f1", "5f2", "5g1", "5g2", "5g3", "5g4", "5g5", "5g6", "5g7", "5g8", "5g9", "5g10", "5g11", "10r1"}
	if got := klassennamen(t, s, "26/27"); !reflect.DeepEqual(got, soll) {
		t.Fatalf("Klassen %v, erwartet %v", got, soll)
	}
	if got := klassennamen(t, s, "27/28"); len(got) != 0 {
		t.Fatalf("ein anderes Schuljahr bekommt keine Klassen, hat %v", got)
	}

	// Verplante Klassen verschwinden nicht still.
	fla := lehrkraft(t, s, "fla@schule.test", "FLA")
	zuteilen(t, s, "26/27", "5g11", "M", fla)
	if _, err := s.SaveWish(ctx, domain.Wish{UserID: fla, ClassID: klassenID(t, s, "26/27", "5g10"), SubjectID: "M", SchoolYear: "26/27", Priority: 1}); err != nil {
		t.Fatal(err)
	}
	var belegt *KlassenBelegtError
	if err := setze("26/27", gruppe(5, "G", 2), false); !errors.As(err, &belegt) {
		t.Fatalf("erwartet KlassenBelegtError, kam %v", err)
	}
	if strings.Join(belegt.Klassen, " ") != "5g10 5g11" || belegt.Wuensche != 1 || belegt.Zuteilungen != 1 {
		t.Fatalf("Meldung %+v, erwartet 5g10 mit einem Wunsch und 5g11 mit einer Zuteilung", belegt)
	}
	if got := klassennamen(t, s, "26/27"); !reflect.DeepEqual(got, soll) {
		t.Fatalf("nach der Ablehnung darf sich nichts ändern, jetzt %v", got)
	}
	// Ohne Einträge an den wegfallenden Klassen fragt niemand; mit „trotzdem“ gehen sie mit.
	if err := setze("26/27", gruppe(5, "F", 0), false); err != nil {
		t.Fatal(err)
	}
	if err := setze("26/27", gruppe(5, "G", 2), true); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(klassennamen(t, s, "26/27"), " "); got != "5g1 5g2 10r1" {
		t.Fatalf("Klassen %s, erwartet 5g1 5g2 10r1", got)
	}
	if rest := spalte(t, s.db, `SELECT id::text FROM wishes UNION ALL SELECT id::text FROM zuteilungen`); len(rest) != 0 {
		t.Fatalf("Einträge gelöschter Klassen bleiben übrig: %v", rest)
	}
}

func TestUebernimmKlassenvorlage(t *testing.T) {
	s, ctx := NewTestStore(t), context.Background()
	if err := s.UebernimmKlassenvorlage(ctx, "26/27"); err != nil {
		t.Fatal(err)
	}
	klassen, err := s.GetKlassen(ctx, "26/27")
	if err != nil {
		t.Fatal(err)
	}
	gruppen := domain.Klassengruppen(klassen, nil, nil)
	if len(klassen) != 62 || len(gruppen) != 15 || strings.Join(gruppen[0].Klassen, " ") != "5f1 5f2 5f3 5f4" {
		t.Fatalf("%d Klassen in %d Gruppen, erste %+v; erwartet 62 in 15, zuerst 5f1 bis 5f4", len(klassen), len(gruppen), gruppen[0])
	}
	if err := s.UebernimmKlassenvorlage(ctx, "26/27"); !errors.Is(err, ErrKlassenVorhanden) {
		t.Fatalf("ein zweites Mal geht nicht, kam %v", err)
	}
}

func TestSchreibeKlassenFort(t *testing.T) {
	s, ctx := NewTestStore(t), context.Background()
	if err := s.SeedStundentafel(ctx); err != nil {
		t.Fatal(err)
	}
	for _, k := range []domain.Klassenzahl{gruppe(5, "G", 2), gruppe(6, "F", 1), gruppe(7, "R", 1), gruppe(9, "H", 1), gruppe(9, "R", 1), gruppe(10, "G", 1)} {
		if err := s.SetzeKlassenzahl(ctx, "26/27", k, false); err != nil {
			t.Fatal(err)
		}
	}
	fla, weg := lehrkraft(t, s, "fla@schule.test", "FLA"), lehrkraft(t, s, "weg@schule.test", "WEG")
	zuteilen(t, s, "26/27", "5g1", "M", fla)
	zuteilen(t, s, "26/27", "5g2", "M", fla)
	zuteilen(t, s, "26/27", "5g2", "D", weg)  // gelöscht: kommt nicht mit
	zuteilen(t, s, "26/27", "10g1", "M", fla) // Klasse läuft aus
	if _, err := s.db.Exec(`UPDATE users SET deleted_at = NOW() WHERE id = $1`, weg); err != nil {
		t.Fatal(err)
	}

	f, err := s.SchreibeKlassenFort(ctx, "26/27", "27/28", true)
	if err != nil {
		t.Fatal(err)
	}
	// 5g und 7r fangen neu an, 6f, 9h und 10g enden, 9r wird 10r.
	if got := strings.Join(klassennamen(t, s, "27/28"), " "); got != "5g1 5g2 6g1 6g2 7r1 8r1 10r1" {
		t.Fatalf("Klassen im neuen Jahr: %s", got)
	}
	if f != (domain.Fortschreibung{SchoolYear: "27/28", Klassen: 7, Zuteilungen: 2, Ausgelassen: 2}) {
		t.Fatalf("Ergebnis %+v", f)
	}
	neue, err := s.GetZuteilungen(ctx, "27/28")
	if err != nil {
		t.Fatal(err)
	}
	if len(neue) != 2 || neue[0].ClassID != klassenID(t, s, "27/28", "6g1") || neue[0].UserKuerzel != "FLA" || neue[0].Herkunft != domain.HerkunftHand {
		t.Fatalf("Zuteilungen im neuen Jahr: %+v", neue)
	}
	if alt, _ := s.GetZuteilungen(ctx, "26/27"); len(alt) != 3 { // die von WEG zählt nicht mehr
		t.Fatalf("das alte Jahr bleibt, wie es ist, zeigt jetzt %d Zuteilungen", len(alt))
	}

	// Ein zweiter Lauf legt nichts doppelt an und überschreibt keine neue Zuteilung.
	if f, err = s.SchreibeKlassenFort(ctx, "26/27", "27/28", true); err != nil || f.Klassen != 0 || f.Zuteilungen != 0 {
		t.Fatalf("zweiter Lauf: %+v, %v", f, err)
	}
	if f, err = s.SchreibeKlassenFort(ctx, "27/28", "28/29", false); err != nil || f.Klassen == 0 || f.Zuteilungen != 0 {
		t.Fatalf("ohne Zuteilungen: %+v, %v", f, err)
	}
}
