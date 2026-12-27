package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"schul-orga/backend/internal/api/live"
	"schul-orga/backend/internal/config"
	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/mail"
	"schul-orga/backend/internal/store"
)

// abfragePruefstand: drei Lehrkräfte – FLA hat abgegeben, PFL nicht, ABC hat keine Adresse – und
// ein Briefkasten statt des Mailservers.
type abfragePruefstand struct {
	h          *Handler
	store      *store.MockStore
	post       map[string][2]string // Adresse → Betreff, Text
	geoeffnet  map[string]time.Time
	laeuftBis  *time.Time
	postFehler error
}

func neuerAbfragePruefstand() *abfragePruefstand {
	p := &abfragePruefstand{post: map[string][2]string{}, geoeffnet: map[string]time.Time{}, store: &store.MockStore{}}
	abgegeben := time.Now()
	p.store.GetPlanungslehrkraefteFunc = func(context.Context, string) ([]domain.Planungslehrkraft, error) {
		return []domain.Planungslehrkraft{
			{Lehrkraft: domain.Lehrkraft{Kuerzel: "ABC"}},
			{Lehrkraft: fla, Einsatzwuensche: domain.Einsatzwuensche{AbgegebenAm: &abgegeben}},
			{Lehrkraft: domain.Lehrkraft{Kuerzel: "PFL", Email: "pfl@schule.test"}}}, nil
	}
	p.store.StarteAbfrageFunc = func(_ context.Context, jahr string, frist time.Time) error {
		if _, da := p.geoeffnet[jahr]; da {
			return domain.ErrInzwischenAnders
		}
		p.geoeffnet[jahr] = frist
		return nil
	}
	p.store.OeffneAbfrageFunc = func(_ context.Context, jahr string, frist time.Time) error {
		p.geoeffnet[jahr] = frist
		return nil
	}
	p.store.GetAbfrageFunc = func(_ context.Context, jahr string) (domain.Abfrage, error) {
		return domain.Abfrage{SchoolYear: jahr, Laeuft: p.laeuftBis != nil, Frist: p.laeuftBis}, nil
	}
	p.h = &Handler{store: p.store, config: &config.Config{}, notifier: &mail.MockNotifier{SendenFunc: func(an string, n mail.Nachricht) error {
		p.post[an] = [2]string{n.Betreff, n.Satz}
		return p.postFehler
	}}}
	return p
}

func schicke(handler http.HandlerFunc, body string) *httptest.ResponseRecorder {
	rr := httptest.NewRecorder()
	handler(rr, asUser(httptest.NewRequest(http.MethodPost, "/api/planung/abfrage", strings.NewReader(body)), "sl@schule.test", domain.RoleAdmin))
	return rr
}

func abfrageBody(frist, text string, testmodus bool) string {
	b, _ := json.Marshal(abfrageAnfrage{SchoolYear: "27/28", Frist: frist, Text: text, Testmodus: testmodus})
	return string(b)
}

func inTagen(n int) string { return time.Now().AddDate(0, 0, n).Format("2006-01-02") }

// Der Testmodus startet die Abfrage, aber niemand bekommt eine Mail.
func TestStartAbfrage_TestmodusVerschicktNichts(t *testing.T) {
	p := neuerAbfragePruefstand()
	rr := schicke(p.h.HandleStartAbfrage, abfrageBody(inTagen(10), "", true))
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), `"gesendet":0`) {
		t.Fatalf("%d %s", rr.Code, rr.Body)
	}
	if len(p.post) != 0 {
		t.Fatalf("im Testmodus ging Post raus: %v", p.post)
	}
	frist := p.geoeffnet["27/28"].In(time.Local)
	if frist.Format("2006-01-02 15:04:05") != inTagen(10)+" 23:59:59" {
		t.Fatalf("die Frist gilt bis zum Ende des Tages, ist aber %v", frist)
	}
}

func TestStartAbfrage_LaedtAlleMitAdresseEin(t *testing.T) {
	p := neuerAbfragePruefstand()
	rr := schicke(p.h.HandleStartAbfrage, abfrageBody(inTagen(10), "Bitte bis zum [Frist] eintragen.", false))
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), `"gesendet":2`) {
		t.Fatalf("%d %s", rr.Code, rr.Body)
	}
	datum := time.Now().AddDate(0, 0, 10).Format("02.01.2006")
	if len(p.post) != 2 || p.post["pfl@schule.test"] != [2]string{"Einsatzwünsche 27/28: Abgabe bis " + datum, "Bitte bis zum " + datum + " eintragen."} {
		t.Fatalf("Post: %v", p.post)
	}
}

// Aus einem zweiten Fenster, das noch „Starten“ zeigt, bekommt niemand eine zweite Einladung.
func TestStartAbfrage_NurEinmal(t *testing.T) {
	p := neuerAbfragePruefstand()
	body := abfrageBody(inTagen(10), "Bitte eintragen.", false)
	if rr := schicke(p.h.HandleStartAbfrage, body); rr.Code != http.StatusOK || len(p.post) != 2 {
		t.Fatalf("erster Start: %d %s, Post %v", rr.Code, rr.Body, p.post)
	}
	clear(p.post)
	rr := schicke(p.h.HandleStartAbfrage, body)
	if rr.Code != http.StatusConflict || !strings.Contains(rr.Body.String(), "schon gestartet") || len(p.post) != 0 {
		t.Errorf("zweiter Start: %d %s, Post %v", rr.Code, rr.Body, p.post)
	}
	if rr := schicke(p.h.HandlePutFrist, abfrageBody(inTagen(20), "", false)); rr.Code != http.StatusOK || len(p.post) != 0 {
		t.Errorf("neue Frist: %d %s, Post %v", rr.Code, rr.Body, p.post)
	}
}

func TestStartAbfrage_LehntAb(t *testing.T) {
	faelle := map[string]struct {
		body            string
		veroeffentlicht bool
		code            int
	}{
		"Frist vorbei":         {body: abfrageBody(inTagen(-1), "Text", false), code: http.StatusBadRequest},
		"Frist unlesbar":       {body: abfrageBody("bald", "Text", false), code: http.StatusBadRequest},
		"Mail ohne Text":       {body: abfrageBody(inTagen(3), "  ", false), code: http.StatusBadRequest},
		"Schuljahr ungültig":   {body: `{"school_year":"27/29","frist":"2099-01-01","testmodus":true}`, code: http.StatusBadRequest},
		"schon veröffentlicht": {body: abfrageBody(inTagen(3), "Text", false), veroeffentlicht: true, code: http.StatusConflict},
	}
	for name, f := range faelle {
		p := neuerAbfragePruefstand()
		p.store.VeroeffentlichtAmFunc = func(context.Context, string) (*time.Time, error) {
			if !f.veroeffentlicht {
				return nil, nil
			}
			am := time.Now()
			return &am, nil
		}
		rr := schicke(p.h.HandleStartAbfrage, f.body)
		if rr.Code != f.code || len(p.post) != 0 || len(p.geoeffnet) != 0 {
			t.Errorf("%s: %d %s, Post %v, geöffnet %v", name, rr.Code, rr.Body, p.post, p.geoeffnet)
		}
	}
}

// Jeder Schritt meldet sich in den offenen Fenstern: Ein zweites zeigte sonst weiter „Starten“.
func TestPlanungsstand_OffeneFensterErfahrenEs(t *testing.T) {
	p := neuerAbfragePruefstand()
	p.h.live = live.NeuerHub()
	fenster, _ := p.h.live.Verbinden(domain.Person{Adresse: "zweites@schule.test"})
	for name, handler := range map[string]http.HandlerFunc{
		"starten": p.h.HandleStartAbfrage, "neue Frist": p.h.HandlePutFrist, "beenden": p.h.HandleBeendeAbfrage,
		"veröffentlichen": p.h.HandleVeroeffentlichen, "zurücknehmen": p.h.HandleZuruecknehmen,
	} {
		if rr := schicke(handler, abfrageBody(inTagen(5), "", true)); rr.Code != http.StatusOK {
			t.Fatalf("%s: %d %s", name, rr.Code, rr.Body)
		}
		select {
		case e := <-fenster.Ereignisse():
			if e.Art != live.Planungsstand {
				t.Errorf("%s: Ereignis %q", name, e.Art)
			}
		default:
			t.Errorf("%s: kein Ereignis", name)
		}
	}
}

// Heute ist noch ein gültiger letzter Tag, und eine neue Frist verschickt nichts.
func TestPutFrist_HeuteOhneMail(t *testing.T) {
	p := neuerAbfragePruefstand()
	if rr := schicke(p.h.HandlePutFrist, abfrageBody(inTagen(0), "", false)); rr.Code != http.StatusOK {
		t.Fatalf("%d %s", rr.Code, rr.Body)
	}
	if len(p.post) != 0 || p.geoeffnet["27/28"].Before(time.Now()) {
		t.Fatalf("Post %v, Frist %v", p.post, p.geoeffnet["27/28"])
	}
}

func TestErinnern_NurWerNochNichtAbgegebenHat(t *testing.T) {
	p := neuerAbfragePruefstand()
	body := abfrageBody("", "Es fehlt noch Ihr Wunsch.", false)
	if rr := schicke(p.h.HandleErinnern, body); rr.Code != http.StatusConflict || len(p.post) != 0 {
		t.Fatalf("ohne laufende Abfrage gibt es nichts zu erinnern: %d, Post %v", rr.Code, p.post)
	}
	bis := time.Now().AddDate(0, 0, 2)
	p.laeuftBis = &bis
	if rr := schicke(p.h.HandleErinnern, body); rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), `"gesendet":1`) {
		t.Fatalf("%d %s", rr.Code, rr.Body)
	}
	if _, pfl := p.post["pfl@schule.test"]; len(p.post) != 1 || !pfl {
		t.Fatalf("nur PFL fehlt noch, Post ging an %v", p.post)
	}
}

// Was nicht in die Warteschlange kam, zählt nicht als gesendet.
func TestVersand_FehlerZaehlenNicht(t *testing.T) {
	p := neuerAbfragePruefstand()
	p.postFehler = errors.New("Warteschlange voll")
	if rr := schicke(p.h.HandleStartAbfrage, abfrageBody(inTagen(3), "Text", false)); !strings.Contains(rr.Body.String(), `"gesendet":0`) {
		t.Fatalf("%d %s", rr.Code, rr.Body)
	}
}
