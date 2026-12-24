package auth

import (
	"context"
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"schul-orga/backend/internal/config"
	"schul-orga/backend/internal/store"
)

// Die beiden Cookies der Anmeldung: „session“ sieht kein Skript, verschlüsselt gehen sie, wo es geht,
// und Abmelden löscht beide.
func TestCookiesDerAnmeldung(t *testing.T) {
	verschluesselt := func(r *http.Request) { r.TLS = &tls.ConnectionState{} }
	proxy := func(r *http.Request) { r.Header.Set("X-Forwarded-Proto", "https") }
	for name, f := range map[string]struct {
		env        string
		trustProxy bool
		anfrage    func(*http.Request)
		secure     bool
	}{
		"Entwicklung":                 {"development", false, func(*http.Request) {}, false},
		"Produktion, HTTP vom Proxy":  {"production", false, func(*http.Request) {}, true},
		"HTTPS":                       {"development", false, verschluesselt, true},
		"HTTPS vor dem Proxy":         {"development", true, proxy, true},
		"Kopfzeile, der keiner traut": {"development", false, proxy, false},
	} {
		cfg := &config.Config{}
		cfg.Security = config.SecurityConfig{Env: f.env, TrustProxy: f.trustProxy, DisableAuth: true, SessionTTL: 24 * time.Hour,
			LoginRateLimit: config.RateLimitConfig{MaxRequests: 100, Window: time.Minute}}
		h := NewHandler(&store.MockStore{
			SaveSessionFunc:   func(context.Context, string, string, string, time.Time) error { return nil },
			DeleteSessionFunc: func(context.Context, string) error { return nil },
		}, cfg)
		cookies := func(ziel http.HandlerFunc, koerper string) (session, csrf *http.Cookie) {
			r := httptest.NewRequest(http.MethodPost, "/x", strings.NewReader(koerper))
			f.anfrage(r)
			w := httptest.NewRecorder()
			ziel(w, r)
			alle := w.Result().Cookies()
			if w.Code != http.StatusOK || len(alle) != 2 || alle[0].Name != "session" || alle[1].Name != "csrf_token" {
				t.Fatalf("%s: %d, Cookies %v", name, w.Code, alle)
			}
			for _, c := range alle {
				if c.Secure != f.secure || c.SameSite != http.SameSiteLaxMode || c.Path != "/" || c.HttpOnly != (c.Name == "session") {
					t.Errorf("%s: %+v", name, c)
				}
			}
			return alle[0], alle[1]
		}
		if s, c := cookies(h.IMAPLogin, `{"username":"anna","password":"x"}`); s.Value == "" || c.Value == "" || s.Value == c.Value || s.MaxAge != 86400 || c.MaxAge != 86400 {
			t.Errorf("%s: angemeldet mit %+v, %+v", name, s, c)
		}
		if s, c := cookies(h.Logout, ""); s.Value+c.Value != "" || s.MaxAge != -1 || c.MaxAge != -1 {
			t.Errorf("%s: abgemeldet mit %+v, %+v", name, s, c)
		}
	}
}
