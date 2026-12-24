package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"schul-orga/backend/internal/config"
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
