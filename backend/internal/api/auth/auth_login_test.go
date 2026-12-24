package auth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"schul-orga/backend/internal/config"
	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/store"
)

// Die Adresse sagt, wer jemand ist: Groß geschrieben darf keine zweite Person daraus werden.
func TestAnmeldungSchreibtAdresseKlein(t *testing.T) {
	cfg := &config.Config{Security: config.SecurityConfig{DisableAuth: true, SessionTTL: time.Hour, LoginRateLimit: config.RateLimitConfig{MaxRequests: 100, Window: time.Minute}}}
	var adressen []string
	h := NewHandler(&store.MockStore{SaveSessionFunc: func(_ context.Context, _, _, adresse string, _ time.Time) error {
		adressen = append(adressen, adresse)
		return nil
	}}, cfg)
	for _, name := range []string{"Weber", "WEBER@Schule.test"} {
		w := httptest.NewRecorder()
		h.IMAPLogin(w, httptest.NewRequest(http.MethodPost, "/x", strings.NewReader(`{"username":"`+name+`","password":"x"}`)))
	}
	if want := []string{"weber@schule.test", "weber@schule.test"}; !slices.Equal(adressen, want) {
		t.Errorf("Sitzungen für %v, erwartet %v", adressen, want)
	}
}

// Antwortet der Mailserver der Schule nicht, liegt es nicht am Passwort, und das steht dann auch da.
func TestAnmeldungOhneMailserver(t *testing.T) {
	cfg := &config.Config{}
	cfg.Security.LoginRateLimit = config.RateLimitConfig{MaxRequests: 100, Window: time.Minute}
	cfg.Email = config.EmailConfig{IMAPHost: "127.0.0.1", IMAPPort: "1", MailDomain: "schule.test"} // hier hört niemand
	h := NewHandler(&store.MockStore{}, cfg)
	for name, f := range map[string]struct {
		code int
		text string
	}{
		"anna":               {http.StatusServiceUnavailable, "Mailserver der Schule nicht antwortet"},
		"anna@anderswo.test": {http.StatusUnauthorized, "Benutzername und Passwort"},
	} {
		w := httptest.NewRecorder()
		h.IMAPLogin(w, httptest.NewRequest(http.MethodPost, "/x", strings.NewReader(`{"username":"`+name+`","password":"geheim"}`)))
		if w.Code != f.code || !strings.Contains(w.Body.String(), f.text) || len(w.Result().Cookies()) != 0 {
			t.Errorf("%s: %d %s, erwartet %d mit „%s“ und ohne Cookies", name, w.Code, w.Body, f.code, f.text)
		}
	}
}

// Das Passwort stimmt schon. Hinein kommt trotzdem nur, wer eingetragen ist: Ein Postfach an der
// Schule haben vielleicht auch Schülerinnen und Schüler.
func TestAnmeldungNurFuerEingetragene(t *testing.T) {
	for _, f := range []struct {
		name, email string
		fehler      error
		code        int
		text        string
	}{
		{"Kollegium", "weber@schule.test", nil, http.StatusOK, ""},
		{"nicht eingetragen", "lena.schmidt@schule.test", nil, http.StatusForbidden, "noch nicht eingetragen"},
		{"Datenbank weg", "weber@schule.test", errors.New("weg"), http.StatusInternalServerError, "konnte nicht gespeichert"},
	} {
		sitzungen := 0
		m := &store.MockStore{SaveSessionFunc: func(context.Context, string, string, string, time.Time) error {
			sitzungen++
			return nil
		}}
		m.Lehrkraefte, m.Fehler = []domain.Lehrkraft{{Email: "weber@schule.test"}}, f.fehler
		cfg := &config.Config{}
		cfg.Security.SessionTTL = time.Hour
		w := httptest.NewRecorder()
		NewHandler(m, cfg).einlassen(w, httptest.NewRequest(http.MethodPost, "/x", nil), f.email)
		drin := f.code == http.StatusOK
		if w.Code != f.code || !strings.Contains(w.Body.String(), f.text) || (sitzungen == 1) != drin || (len(w.Result().Cookies()) == 2) != drin {
			t.Errorf("%s: %d %s, %d Sitzungen, erwartet %d mit „%s“", f.name, w.Code, w.Body, sitzungen, f.code, f.text)
		}
	}
}
