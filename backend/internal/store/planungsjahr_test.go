package store

import (
	"context"
	"errors"
	"testing"
	"time"

	"schul-orga/backend/internal/domain"
)

func TestAbfrage_FristBeendenPlanungsjahr(t *testing.T) {
	s, ctx := NewTestStore(t), context.Background()
	planungsjahr := func(soll string) {
		t.Helper()
		if got, err := s.GetPlanungsjahr(ctx, "26/27"); err != nil || got != soll {
			t.Fatalf("Planungsjahr %q (%v), erwartet %q", got, err, soll)
		}
	}
	laeuft := func(jahr string, soll bool) {
		t.Helper()
		if a, err := s.GetAbfrage(ctx, jahr); err != nil || a.Laeuft != soll {
			t.Fatalf("Abfrage %s: %+v (%v), erwartet läuft %v", jahr, a, err, soll)
		}
	}
	oeffne := func(jahr string, frist time.Time) {
		t.Helper()
		if err := s.OeffneAbfrage(ctx, jahr, frist); err != nil {
			t.Fatal(err)
		}
	}
	gestern, naechsteWoche := time.Now().AddDate(0, 0, -1), time.Now().AddDate(0, 0, 7)

	// Nie gestartet: geplant wird für das laufende Schuljahr, niemand kann eintragen.
	planungsjahr("26/27")
	laeuft("26/27", false)
	if a, err := s.GetAbfrage(ctx, "26/27"); err != nil || a.Frist != nil {
		t.Fatalf("nie gestartete Abfrage: %+v, %v", a, err)
	}

	// Im Frühjahr startet die Abfrage für das nächste Jahr: Ab dann gilt dieses.
	oeffne("27/28", naechsteWoche)
	planungsjahr("27/28")
	laeuft("27/28", true)
	laeuft("26/27", false)

	// Die Frist entscheidet, nicht nur der Schalter; danach bleibt es beim geplanten Jahr.
	oeffne("27/28", gestern)
	laeuft("27/28", false)
	planungsjahr("27/28")
	oeffne("27/28", naechsteWoche)
	laeuft("27/28", true)
	if err := s.BeendeAbfrage(ctx, "27/28"); err != nil {
		t.Fatal(err)
	}
	laeuft("27/28", false)
	planungsjahr("27/28")

	// Eine laufende Abfrage geht vor, auch wenn es eine spätere, beendete gibt.
	oeffne("26/27", naechsteWoche)
	planungsjahr("26/27")
}

// Gestartet wird eine Abfrage einmal, danach ändert sich nur noch ihre Frist.
func TestStarteAbfrage_NurEinmal(t *testing.T) {
	s, ctx := NewTestStore(t), context.Background()
	starten := func(tage int) func() error {
		return func() error { return s.StarteAbfrage(ctx, "27/28", time.Now().AddDate(0, 0, tage)) }
	}
	schon := 0
	for _, err := range zugleich(starten(7), starten(7), starten(7)) {
		if errors.Is(err, domain.ErrInzwischenAnders) {
			schon++
		} else {
			pruefe(t, err)
		}
	}
	if a, err := s.GetAbfrage(ctx, "27/28"); err != nil || !a.Laeuft || schon != 2 {
		t.Errorf("Abfrage %+v (%v), %d von 3 kamen zu spät, erwartet 2", a, err, schon)
	}
	pruefe(t, s.BeendeAbfrage(ctx, "27/28"))
	if err := starten(9)(); !errors.Is(err, domain.ErrInzwischenAnders) {
		t.Errorf("beendet und noch einmal gestartet: %v", err)
	}
	pruefe(t, s.OeffneAbfrage(ctx, "27/28", time.Now().AddDate(0, 0, 9)))
	if a, _ := s.GetAbfrage(ctx, "27/28"); !a.Laeuft {
		t.Error("wieder geöffnet läuft sie nicht")
	}
}

func TestVeroeffentlichen(t *testing.T) {
	s, ctx := NewTestStore(t), context.Background()
	if err := s.OeffneAbfrage(ctx, "27/28", time.Now().AddDate(0, 0, 7)); err != nil {
		t.Fatal(err)
	}
	if jahr, err := s.GetVeroeffentlichtesJahr(ctx); err != nil || jahr != "" {
		t.Fatalf("noch nichts veröffentlicht, kam %q (%v)", jahr, err)
	}
	for _, jahr := range []string{"26/27", "27/28"} {
		if err := s.Veroeffentliche(ctx, jahr); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Veroeffentliche(ctx, "27/28"); !errors.Is(err, domain.ErrInzwischenAnders) {
		t.Fatalf("zum zweiten Mal veröffentlicht: %v", err)
	}
	if jahr, _ := s.GetVeroeffentlichtesJahr(ctx); jahr != "27/28" {
		t.Fatalf("jüngstes veröffentlichtes Jahr %q, erwartet 27/28", jahr)
	}
	if a, _ := s.GetAbfrage(ctx, "27/28"); a.Laeuft {
		t.Fatal("Veröffentlichen beendet die Abfrage")
	}
	if am, err := s.VeroeffentlichtAm(ctx, "27/28"); err != nil || am == nil || time.Since(*am) > time.Minute {
		t.Fatalf("veröffentlicht am %v (%v)", am, err)
	}
	if err := s.NimmZurueck(ctx, "27/28"); err != nil {
		t.Fatal(err)
	}
	if am, _ := s.VeroeffentlichtAm(ctx, "27/28"); am != nil {
		t.Fatal("zurückgenommen heißt nicht mehr veröffentlicht")
	}
	if jahr, _ := s.GetVeroeffentlichtesJahr(ctx); jahr != "26/27" {
		t.Fatalf("danach gilt wieder 26/27, kam %q", jahr)
	}
}

func TestGetMatrixData_JeSchuljahr(t *testing.T) {
	s, ctx := NewTestStore(t), context.Background()
	if err := s.SeedStundentafel(ctx); err != nil {
		t.Fatal(err)
	}
	for jahr, anzahl := range map[string]int{"26/27": 3, "27/28": 1} {
		if err := s.SetzeKlassenzahl(ctx, jahr, gruppe(5, "G", anzahl), false); err != nil {
			t.Fatal(err)
		}
		m, err := s.GetMatrixData(ctx, jahr)
		if err != nil {
			t.Fatal(err)
		}
		if len(m.Classes) != anzahl || len(m.Subjects) == 0 || len(m.CurriculumHours) == 0 {
			t.Errorf("%s: %d Klassen, %d Fächer, %d Stunden", jahr, len(m.Classes), len(m.Subjects), len(m.CurriculumHours))
		}
	}
	if leer, err := s.GetMatrixData(ctx, "28/29"); err != nil || leer.Classes == nil || len(leer.Classes) != 0 {
		t.Errorf("ein Jahr ohne Klassen liefert eine leere Liste: %+v (%v)", leer.Classes, err)
	}
}
