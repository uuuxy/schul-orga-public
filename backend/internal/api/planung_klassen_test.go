package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/store"
)

func TestGetKlassen_GruppenUndVorjahr(t *testing.T) {
	m := &store.MockStore{}
	m.GetKlassenFunc = func(context.Context, string) ([]domain.Class, error) { return make([]domain.Class, 60), nil }
	m.GetKlassengruppenFunc = func(_ context.Context, jahr string) ([]domain.Klassengruppe, error) {
		if jahr != "27/28" {
			t.Errorf("Gruppen für %s", jahr)
		}
		klassen := []domain.Class{{Name: "5f1", GradeLevel: 5}, {Name: "5g1", GradeLevel: 5}, {Name: "5g2", GradeLevel: 5}, {Name: "6g1", GradeLevel: 6}}
		return domain.Klassengruppen(klassen,
			[]domain.Subject{{ID: "DAZ", Name: "Deutsch als Zweitsprache"}, {ID: "M", Name: "Mathematik"}, {ID: "TUT", Name: "Tutorium", IsSpecialRole: true}},
			[]domain.CurriculumHour{{Grade: 5, Branch: "G", SubjectID: "M", HoursPerWeek: 4}, {Grade: 5, Branch: "F", SubjectID: "M", HoursPerWeek: 5}}), nil
	}
	rr := httptest.NewRecorder()
	(&Handler{store: m}).HandleGetKlassen(rr, httptest.NewRequest(http.MethodGet, "/x?year=27/28", nil))
	var got klassenAntwort
	if err := json.Unmarshal(rr.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Vorjahr != "26/27" || got.VorjahrKlassen != 60 || len(got.Gruppen) != 3 {
		t.Fatalf("%+v", got)
	}
	if g := got.Gruppen[1]; g.Jahrgang != 5 || g.Zweig != "G" || strings.Join(g.Klassen, " ") != "5g1 5g2" {
		t.Fatalf("zweite Gruppe %+v, erwartet 5g1 und 5g2", g)
	}
	// Die Fächer mit Stunden zuerst, dann die übrigen; das Tutorium hat nur die Oberstufe.
	if want := []domain.Fachstunden{{SubjectID: "M", Fach: "Mathematik", Stunden: 4}, {SubjectID: "DAZ", Fach: "Deutsch als Zweitsprache"}}; !slices.Equal(got.Gruppen[1].Stunden, want) {
		t.Fatalf("Stunden %+v, erwartet %+v", got.Gruppen[1].Stunden, want)
	}
}

func TestPutKlassen(t *testing.T) {
	var gesetzt []domain.Klassenzahl
	m := &store.MockStore{}
	m.SetzeKlassenzahlFunc = func(_ context.Context, _ string, k domain.Klassenzahl, trotzdem bool) error {
		if !trotzdem && k.Anzahl == 1 {
			return &store.KlassenBelegtError{Klassen: []string{"5g2", "5g3"}, Wuensche: 4, Zuteilungen: 1}
		}
		gesetzt = append(gesetzt, k)
		return nil
	}
	h := &Handler{store: m}
	for name, body := range map[string]string{
		"Jahrgang 4":     `{"school_year":"27/28","jahrgang":4,"zweig":"G","anzahl":2}`,
		"Zweig X":        `{"school_year":"27/28","jahrgang":5,"zweig":"X","anzahl":2}`,
		"zu viele":       `{"school_year":"27/28","jahrgang":5,"zweig":"G","anzahl":200}`,
		"negativ":        `{"school_year":"27/28","jahrgang":5,"zweig":"G","anzahl":-1}`,
		"kein Schuljahr": `{"jahrgang":5,"zweig":"G","anzahl":2}`,
		"10 Stunden":     `{"school_year":"27/28","jahrgang":5,"zweig":"G","anzahl":2,"stunden":[{"subject_id":"D","stunden":10}]}`,
		"keine Stunden":  `{"school_year":"27/28","jahrgang":5,"zweig":"G","anzahl":2,"stunden":[{"subject_id":"D","stunden":0}]}`,
	} {
		if rr := schicke(h.HandlePutKlassen, body); rr.Code != http.StatusBadRequest || len(gesetzt) != 0 {
			t.Errorf("%s: %d %s", name, rr.Code, rr.Body)
		}
	}

	rr := schicke(h.HandlePutKlassen, `{"school_year":"27/28","jahrgang":5,"zweig":"G","anzahl":1}`)
	if rr.Code != http.StatusConflict || !strings.Contains(rr.Body.String(), "Zu 5g2, 5g3 gibt es schon 4 Wünsche und 1 Zuteilung. Sie werden mit gelöscht.") {
		t.Fatalf("verplante Klassen: %d %s", rr.Code, rr.Body)
	}
	if rr := schicke(h.HandlePutKlassen, `{"school_year":"27/28","jahrgang":5,"zweig":"G","anzahl":1,"trotzdem":true}`); rr.Code != http.StatusOK || len(gesetzt) != 1 || gesetzt[0].Stunden != nil {
		t.Fatalf("mit „trotzdem“, ohne Stunden: %d %s, gesetzt %+v", rr.Code, rr.Body, gesetzt)
	}
	mitStunden := `{"school_year":"27/28","jahrgang":5,"zweig":"G","anzahl":2,"stunden":[{"subject_id":"D","fach":"Deutsch","stunden":5}]}`
	if rr := schicke(h.HandlePutKlassen, mitStunden); rr.Code != http.StatusOK || len(gesetzt) != 2 || gesetzt[1].Stunden[0].Stunden != 5 {
		t.Fatalf("mit Stunden: %d %s, gesetzt %+v", rr.Code, rr.Body, gesetzt)
	}
}

func TestPutKurse(t *testing.T) {
	var gesetzt []domain.Kursjahrgang
	m := &store.MockStore{}
	m.SetzeKurseFunc = func(_ context.Context, _ string, j domain.Kursjahrgang, trotzdem bool) error {
		if !trotzdem {
			return &store.KlassenBelegtError{Klassen: []string{"A 1", "A 2", "A 3", "A 4", "A 5", "A 6", "A 7"}, Wuensche: 7}
		}
		gesetzt = append(gesetzt, j)
		return nil
	}
	h := &Handler{store: m}
	kurse := func(jahrgang, fach, zahlen string) string {
		return `{"school_year":"27/28","trotzdem":true,"jahrgang":` + jahrgang + `,"kurse":[{"subject_id":"` + fach + `",` + zahlen + `}]}`
	}
	for name, body := range map[string]string{
		"Jahrgang 10":                  kurse("10", "D", `"kurse":2,"stunden":4`),
		"Fach nicht in der Oberstufe":  kurse("12", "AL", `"kurse":2,"stunden":4`),
		"zu viele Kurse":               kurse("12", "D", `"kurse":21,"stunden":4`),
		"ohne Stunden":                 kurse("12", "D", `"kurse":2`),
		"Leistungskurs in der E-Phase": kurse("11", "D", `"kurse":2,"leistungskurse":1,"stunden":3`),
		"Leistungskurs im Tutorium":    kurse("12", "TUT", `"kurse":2,"leistungskurse":1,"stunden":1`),
		"kein Schuljahr":               `{"jahrgang":12,"kurse":[]}`,
	} {
		if rr := schicke(h.HandlePutKurse, body); rr.Code != http.StatusBadRequest || len(gesetzt) != 0 {
			t.Errorf("%s: %d %s", name, rr.Code, rr.Body)
		}
	}
	rr := schicke(h.HandlePutKurse, `{"school_year":"27/28","jahrgang":12,"kurse":[]}`)
	if rr.Code != http.StatusConflict || !strings.Contains(rr.Body.String(), "Zu A 1, A 2, A 3, A 4, A 5 und 2 weiteren gibt es schon 7 Wünsche. Sie werden mit gelöscht.") {
		t.Fatalf("verplante Kurse: %d %s", rr.Code, rr.Body)
	}
	if rr := schicke(h.HandlePutKurse, kurse("12", "D", `"kurse":6,"leistungskurse":2,"stunden":4`)); rr.Code != http.StatusOK || len(gesetzt) != 1 || gesetzt[0].Kurse[0].Leistungskurse != 2 {
		t.Fatalf("mit „trotzdem“: %d %s, %+v", rr.Code, rr.Body, gesetzt)
	}
}

func TestKlassenvorlage_NurOhneKlassen(t *testing.T) {
	m := &store.MockStore{}
	m.UebernimmKlassenvorlageFunc = func(context.Context, string) error { return store.ErrKlassenVorhanden }
	if rr := schicke((&Handler{store: m}).HandlePostKlassenvorlage, `{"school_year":"27/28"}`); rr.Code != http.StatusConflict {
		t.Fatalf("%d %s", rr.Code, rr.Body)
	}
}

func TestFortschreiben_InsFolgejahr(t *testing.T) {
	m := &store.MockStore{}
	m.SchreibeKlassenFortFunc = func(_ context.Context, von, nach string, mit bool) (domain.Fortschreibung, error) {
		if von != "26/27" || nach != "27/28" || !mit {
			t.Fatalf("von %s nach %s, Zuteilungen %v", von, nach, mit)
		}
		return domain.Fortschreibung{SchoolYear: nach, Klassen: 61}, nil
	}
	rr := schicke((&Handler{store: m}).HandleFortschreiben, `{"school_year":"26/27","zuteilungen":true}`)
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), `"klassen":61`) {
		t.Fatalf("%d %s", rr.Code, rr.Body)
	}
}
