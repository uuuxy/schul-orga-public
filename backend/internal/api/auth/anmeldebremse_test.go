package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"schul-orga/backend/internal/config"
	"schul-orga/backend/internal/store"
)

// Aus der Schule kommen alle über dieselbe Adresse: Wer sich an einem Konto vertippt oder Passwörter
// durchprobiert, sperrt die anderen nicht aus.
func TestAnmeldungWirdJeKontoGebremst(t *testing.T) {
	cfg := &config.Config{}
	cfg.Security.DisableAuth, cfg.Security.TrustProxy = true, true
	cfg.Security.LoginRateLimit = config.RateLimitConfig{MaxRequests: 3, Window: time.Hour}
	cfg.Email.IMAPHost, cfg.Email.MailDomain = "mock", "schule.test"
	m := &store.MockStore{SaveSessionFunc: func(context.Context, string, string, string, time.Time) error { return nil }}
	h := &Handler{store: m, config: cfg}
	anmelden := func(name, adresse string) int {
		r := httptest.NewRequest(http.MethodPost, "/api/auth/imap-login", strings.NewReader(`{"username":"`+name+`","password":"x"}`))
		r.Header.Set("X-Forwarded-For", adresse)
		w := httptest.NewRecorder()
		h.IMAPLogin(w, r)
		return w.Code
	}
	const schule = "198.51.100.7"
	for i, name := range []string{"anna", "Anna", " anna@schule.test"} {
		if code := anmelden(name, schule); code != http.StatusOK {
			t.Fatalf("Versuch %d: %d", i+1, code)
		}
	}
	if code := anmelden("anna", schule); code != http.StatusTooManyRequests {
		t.Errorf("vierter Versuch an einem Konto: %d, erwartet 429", code)
	}
	if code := anmelden("anna", "203.0.113.9"); code != http.StatusOK {
		t.Errorf("dasselbe Konto von zu Hause: %d", code)
	}
	gebremst := 0
	for i := range 70 {
		switch code := anmelden("lehrkraft"+strconv.Itoa(i), schule); {
		case code == http.StatusTooManyRequests:
			gebremst++
		case code != http.StatusOK:
			t.Fatalf("Konto %d: %d", i, code)
		}
	}
	// 3 × 20 Versuche je Adresse, vier davon sind schon verbraucht.
	if gebremst != 70-56 {
		t.Errorf("%d von 70 Konten gebremst, erwartet %d", gebremst, 70-56)
	}
}
