package api

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"schul-orga/backend/internal/domain"
)

// Eigene Einsatzwünsche ändert nur, wer zum Kollegium gehört, und nur für das Schuljahr, dessen
// Abfrage läuft. Im Frühjahr ist das schon das nächste: Bis 24.12.2026 prüften die Fächer das laufende.
func TestSchreibendeLehrkraft(t *testing.T) {
	m := abfrageLaeuftMock()
	h := &Handler{store: m}
	for name, f := range map[string]struct {
		adresse, jahr, fehler string
		status                int
	}{
		"Abfrage läuft":        {fla.Email, "27/28", "", http.StatusOK},
		"laufendes Schuljahr":  {fla.Email, "26/27", "beendet", http.StatusForbidden},
		"kein Schuljahr":       {fla.Email, "", "Form JJ/JJ", http.StatusBadRequest},
		"nicht im Kollegium":   {"buero@schule.test", "27/28", "kein Kürzel", http.StatusForbidden},
		"ohne Anmeldung nicht": {"", "27/28", "kein Kürzel", http.StatusForbidden},
	} {
		t.Run(name, func(t *testing.T) {
			for schritt, handler := range map[string]http.HandlerFunc{
				`"faecher":["M"]`: h.HandlePutMeineFaecher, `"deputat":25`: h.HandlePutMeineStunden,
				`"ags":"Schach"`: h.HandlePutMeinSonstiges, `"x":1`: h.HandleAbgeben,
			} {
				m.MeineFaecher = nil
				rr := ausfuehren(handler, asUser(alsFLA(http.MethodPut, "/x", `{"school_year":"`+f.jahr+`",`+schritt+`}`), f.adresse, domain.RoleAdmin))
				antwort := erwarte[map[string]any](t, rr, f.status)
				if text, _ := antwort["error"].(string); !strings.Contains(text, f.fehler) || (f.fehler == "") != (text == "") {
					t.Errorf("%s: %q, erwartet %q", schritt, text, f.fehler)
				}
				if gespeichert := len(m.MeineFaecher) > 0; gespeichert && f.status != http.StatusOK {
					t.Errorf("%s trotzdem gespeichert", schritt)
				}
			}
		})
	}
}

func TestMeineEinsatzwuensche_MitSoll(t *testing.T) {
	deputat := 25.5
	m := abfrageLaeuftMock()
	m.MeineFaecher = []string{"M"}
	m.GetMeineEinsatzwuenscheFunc = func(_ context.Context, lehrkraft int, jahr string) (domain.Einsatzwuensche, error) {
		if lehrkraft != fla.ID || jahr != "26/27" {
			t.Errorf("gefragt für %d in %s", lehrkraft, jahr)
		}
		return domain.Einsatzwuensche{
			LehrkraftStunden: domain.LehrkraftStunden{Deputat: &deputat, Reduzierung: 1.5, Grund: "Personalrat"},
			Sonstiges:        domain.Sonstiges{Klassenleitung: "Neu", Hinweis: "bitte nicht die 7b"},
		}, nil
	}
	h := &Handler{store: m}
	got := erwarte[map[string]any](t, ausfuehren(h.HandleGetMeineEinsatzwuensche, alsFLA(http.MethodGet, "/x?year=26/27", "")), http.StatusOK)
	if got["soll"] != 24.0 || got["grund"] != "Personalrat" || got["klassenleitung"] != "Neu" || got["hinweis"] != "bitte nicht die 7b" || got["abgegeben_am"] != nil {
		t.Errorf("Angaben: %v", got)
	}
	if faecher := erwarte[[]domain.Subject](t, ausfuehren(h.HandleGetMeineFaecher, alsFLA(http.MethodGet, "/x", "")), http.StatusOK); len(faecher) != 1 || faecher[0].ID != "M" {
		t.Errorf("Fächer: %+v", faecher)
	}
	ohne := asUser(alsFLA(http.MethodGet, "/x", ""), "buero@schule.test", domain.RoleTeacher)
	if text := fehlertext(t, ausfuehren(h.HandleGetMeineEinsatzwuensche, ohne), http.StatusForbidden); text != ohneKuerzel {
		t.Errorf("ohne Kürzel: %q", text)
	}
}

func TestPutMeineStunden_PrueftDieZahlen(t *testing.T) {
	m := abfrageLaeuftMock()
	var gespeichert *domain.LehrkraftStunden
	m.SaveMeineStundenFunc = func(_ context.Context, _ int, _ string, st domain.LehrkraftStunden) error {
		gespeichert = &st
		return nil
	}
	h := &Handler{store: m}
	for zahlen, fehler := range map[string]string{
		`"deputat":41`: "Deputat", `"deputat":-1`: "Deputat", `"deputat":20,"reduzierung":21`: "Reduzierung", `"reduzierung":-1`: "Reduzierung",
	} {
		rr := ausfuehren(h.HandlePutMeineStunden, alsFLA(http.MethodPut, "/x", `{"school_year":"27/28",`+zahlen+`}`))
		if text := fehlertext(t, rr, http.StatusBadRequest); !strings.Contains(text, fehler) || gespeichert != nil {
			t.Errorf("%s: %q, gespeichert %v", zahlen, text, gespeichert)
		}
	}
	rr := ausfuehren(h.HandlePutMeineStunden, alsFLA(http.MethodPut, "/x", `{"school_year":"27/28","deputat":25.5,"reduzierung":2,"grund":" Personalrat "}`))
	if soll := erwarte[map[string]float64](t, rr, http.StatusOK)["soll"]; soll != 23.5 || gespeichert.Grund != "Personalrat" {
		t.Errorf("Soll %v, gespeichert %+v", soll, gespeichert)
	}
}

func TestPutMeinSonstiges_PrueftDieTexte(t *testing.T) {
	m := abfrageLaeuftMock()
	var gespeichert domain.Sonstiges
	m.SaveMeinSonstigesFunc = func(_ context.Context, _ int, _ string, so domain.Sonstiges) error { gespeichert = so; return nil }
	h := &Handler{store: m}
	senden := func(felder string) int {
		return ausfuehren(h.HandlePutMeinSonstiges, alsFLA(http.MethodPut, "/x", `{"school_year":"27/28",`+felder+`}`)).Code
	}
	if code := senden(`"klassenleitung":"Vielleicht"`); code != http.StatusBadRequest {
		t.Errorf("unbekannte Klassenleitung: %d", code)
	}
	if code := senden(`"ags":"` + strings.Repeat("ä", 2001) + `"`); code != http.StatusBadRequest {
		t.Errorf("2001 Zeichen: %d", code)
	}
	if code := senden(`"ags":"` + strings.Repeat("ä", 2000) + `","klassenleitung":"Fortsetzung"`); code != http.StatusOK || gespeichert.Klassenleitung != "Fortsetzung" {
		t.Errorf("2000 Zeichen: %d, gespeichert %+v", code, gespeichert)
	}
}
