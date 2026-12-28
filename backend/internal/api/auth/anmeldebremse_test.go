package auth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"schul-orga/backend/internal/config"
	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/schulkonto"
	"schul-orga/backend/internal/store"
)

const (
	schule    = "198.51.100.7"
	zuHause   = "203.0.113.9"
	kollegium = 100 // lehrkraft0 bis lehrkraft99
)

// probeAnmeldung: ein Server mit dem Kollegium, drei Versuchen je Konto und „richtig“ als Passwort.
func probeAnmeldung() (*Handler, func(name, passwort, adresse string) int) {
	cfg := &config.Config{}
	cfg.Security.TrustProxy, cfg.Security.SessionTTL = true, time.Hour
	cfg.Security.LoginRateLimit = config.RateLimitConfig{MaxRequests: 3, Window: time.Hour}
	m := &store.MockStore{SaveSessionFunc: func(context.Context, string, string, string, time.Time) error { return nil }}
	for i := range kollegium {
		m.Lehrkraefte = append(m.Lehrkraefte, domain.Lehrkraft{Email: "lehrkraft" + strconv.Itoa(i) + "@schule.test"})
	}
	h := NewHandler(m, cfg)
	h.pruefen = func(_ context.Context, name, passwort string) (string, error) {
		if passwort != "richtig" {
			return "", errors.New("Authentication failed.")
		}
		return strings.TrimSuffix(strings.ToLower(strings.TrimSpace(name)), "@schule.test") + "@schule.test", nil
	}
	return h, func(name, passwort, adresse string) int {
		r := httptest.NewRequest(http.MethodPost, "/api/auth/imap-login", strings.NewReader(`{"username":"`+name+`","password":"`+passwort+`"}`))
		r.Header.Set("X-Forwarded-For", adresse)
		w := httptest.NewRecorder()
		h.IMAPLogin(w, r)
		return w.Code
	}
}

// Wer sich an einem Konto vertippt, wird nur dort gebremst: Aus der Schule kommen alle über dieselbe
// Adresse.
func TestAnmeldungWirdJeKontoGebremst(t *testing.T) {
	_, anmelden := probeAnmeldung()
	for i, name := range []string{"lehrkraft1", "Lehrkraft1", " lehrkraft1@schule.test"} {
		if code := anmelden(name, "richtig", schule); code != http.StatusOK {
			t.Fatalf("Versuch %d: %d", i+1, code)
		}
	}
	if code := anmelden("lehrkraft1", "richtig", schule); code != http.StatusTooManyRequests {
		t.Errorf("vierter Versuch an einem Konto: %d, erwartet 429", code)
	}
	if code := anmelden("lehrkraft1", "richtig", zuHause); code != http.StatusOK {
		t.Errorf("dasselbe Konto von zu Hause: %d", code)
	}
}

// Das ganze Kollegium meldet sich zugleich aus der Schule an. Gebremst wird erst, wer an vielen
// Konten Passwörter durchprobiert.
func TestNurFalschePasswoerterZaehlenJeAdresse(t *testing.T) {
	_, anmelden := probeAnmeldung()
	var alle sync.WaitGroup
	for i := range kollegium {
		alle.Go(func() {
			if code := anmelden("lehrkraft"+strconv.Itoa(i), "richtig", "198.51.100.8"); code != http.StatusOK {
				t.Errorf("Lehrkraft %d: %d", i, code)
			}
		})
	}
	alle.Wait()

	const erlaubt = falschJeAdresse * 3
	for i := range erlaubt + 1 {
		erwartet := http.StatusUnauthorized
		if i == erlaubt {
			erwartet = http.StatusTooManyRequests
		}
		if code := anmelden("fremd"+strconv.Itoa(i), "falsch", "198.51.100.8"); code != erwartet {
			t.Errorf("falsches Passwort %d: %d, erwartet %d", i+1, code, erwartet)
		}
	}
	if code := anmelden("lehrkraft2", "richtig", zuHause); code != http.StatusOK {
		t.Errorf("von einer anderen Adresse: %d", code)
	}
}

// Bremst der Mailserver, bleiben Anmeldungen lange hängen. Von einer Adresse belegen sie nicht alle
// Plätze, und wer keinen mehr bekommt, erfährt, dass es nicht am Passwort liegt.
func TestEineAdresseBelegtNichtAllePlaetze(t *testing.T) {
	h, anmelden := probeAnmeldung()
	pruefen, weiter, angekommen := h.pruefen, make(chan struct{}), make(chan struct{}, 2*zugleichJeAdresse)
	h.pruefen = func(ctx context.Context, name, passwort string) (string, error) {
		if passwort == "falsch" {
			angekommen <- struct{}{}
			<-weiter
		}
		return pruefen(ctx, name, passwort)
	}
	var alle sync.WaitGroup
	for i := range 2 * zugleichJeAdresse {
		alle.Go(func() { anmelden("fremd"+strconv.Itoa(i), "falsch", "192.0.2.66") })
	}
	for range zugleichJeAdresse {
		<-angekommen
	}
	if code := anmelden("lehrkraft3", "richtig", zuHause); code != http.StatusOK {
		t.Errorf("andere Adresse, während eine alles belegt: %d", code)
	}
	ctx, abbrechen := context.WithTimeout(t.Context(), 20*time.Millisecond)
	defer abbrechen()
	if _, ok := h.schlange.anstellen(ctx, "192.0.2.66"); ok || len(angekommen) != 0 {
		t.Errorf("mehr als %d zugleich von einer Adresse", zugleichJeAdresse)
	}
	close(weiter)
	alle.Wait()
	if len(h.schlange.adresse) != 0 {
		t.Errorf("%d Adressen bleiben im Speicher, obwohl niemand mehr wartet", len(h.schlange.adresse))
	}
}

func TestHoechstensJeAdresseLaesstPlatzFuerAndere(t *testing.T) {
	if zugleichJeAdresse > schulkonto.HoechstensZugleich/2 {
		t.Errorf("Eine Adresse darf %d von %d Verbindungen zum Mailserver belegen, mehr als die Hälfte", zugleichJeAdresse, schulkonto.HoechstensZugleich)
	}
}
