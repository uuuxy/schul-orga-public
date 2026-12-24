package auth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"schul-orga/backend/internal/config"
	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/store"
	"schul-orga/backend/internal/util"
)

// anfrage mit den Cookies einer Sitzung; kopf ist der CSRF-Schlüssel, den das Programm mitschickt.
func anfrage(methode, csrfCookie, kopf string) *http.Request {
	r := httptest.NewRequest(methode, "/api/tasks", nil)
	r.AddCookie(&http.Cookie{Name: "session", Value: "token"})
	if csrfCookie != "" {
		r.AddCookie(&http.Cookie{Name: "csrf_token", Value: csrfCookie})
	}
	r.Header.Set("X-CSRF-Token", kopf)
	return r
}

func sitzungBis(ablauf time.Time) func(context.Context, string) (domain.Sitzung, error) {
	return func(_ context.Context, token string) (domain.Sitzung, error) {
		return domain.Sitzung{Adresse: "lk@schule.test", Rolle: domain.RoleTeacher, CSRFHash: util.HashToken("csrf"), Ablauf: ablauf}, nil
	}
}

func durchlassen(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }

func TestCSRFProtection(t *testing.T) {
	m := &store.MockStore{GetSessionFunc: sitzungBis(time.Now().Add(time.Hour))}
	h := NewHandler(m, &config.Config{})
	kette := h.AuthMiddleware(h.CSRFProtection(http.HandlerFunc(durchlassen)))
	for _, f := range []struct {
		name, methode, cookie, kopf string
		code                        int
	}{
		{"lesen geht ohne", http.MethodGet, "", "", http.StatusOK},
		{"der Schlüssel der Sitzung", http.MethodPost, "csrf", "csrf", http.StatusOK},
		{"ohne Kopfzeile, etwa ein fremdes Formular", http.MethodPost, "csrf", "", http.StatusForbidden},
		{"ohne Cookie", http.MethodPost, "", "csrf", http.StatusForbidden},
		{"Cookie und Kopfzeile verschieden", http.MethodPost, "csrf", "anderer", http.StatusForbidden},
		{"beide gleich, aber aus einer anderen Sitzung", http.MethodDelete, "anderer", "anderer", http.StatusForbidden},
	} {
		w := httptest.NewRecorder()
		kette.ServeHTTP(w, anfrage(f.methode, f.cookie, f.kopf))
		if w.Code != f.code {
			t.Errorf("%s: %d, erwartet %d", f.name, w.Code, f.code)
		}
	}
}

// Wer das Programm benutzt, bleibt angemeldet: Ist die halbe Zeit um, beginnt sie von vorn, solange
// die Person eingetragen ist.
func TestAuthMiddleware_Verlaengert(t *testing.T) {
	cfg := &config.Config{}
	cfg.Security.SessionTTL = 24 * time.Hour
	kollegium := []domain.Lehrkraft{{Email: "lk@schule.test"}}
	for _, f := range []struct {
		rest      time.Duration
		kollegium []domain.Lehrkraft
		soll      bool
	}{{20 * time.Hour, kollegium, false}, {5 * time.Minute, kollegium, true}, {5 * time.Minute, nil, false}} {
		rest, soll := f.rest, f.soll
		var bis time.Time
		m := &store.MockStore{GetSessionFunc: sitzungBis(time.Now().Add(rest))}
		m.Lehrkraefte = f.kollegium
		m.ExtendSessionFunc = func(_ context.Context, token string, ablauf time.Time) error {
			bis = ablauf
			return nil
		}
		w := httptest.NewRecorder()
		NewHandler(m, cfg).AuthMiddleware(http.HandlerFunc(durchlassen)).ServeHTTP(w, anfrage(http.MethodGet, "csrf", ""))
		if verlaengert := time.Until(bis) > 23*time.Hour; w.Code != http.StatusOK || verlaengert != soll {
			t.Errorf("noch %v: Code %d, verlängert %v, erwartet %v", rest, w.Code, verlaengert, soll)
		}
		cookies := w.Result().Cookies()
		if soll != (len(cookies) == 2) || soll && (cookies[0].Value != "token" || cookies[1].Value != "csrf" || cookies[1].MaxAge != 86400) {
			t.Errorf("noch %v: Cookies %v", rest, cookies)
		}
	}
}

// Antwortet die Datenbank nicht, ist niemand abgemeldet: Die Oberfläche meldet nur bei 401 ab.
func TestAuthMiddleware_OhneDatenbank(t *testing.T) {
	m := &store.MockStore{}
	h := NewHandler(m, &config.Config{})
	rufen := func(r *http.Request) int {
		w := httptest.NewRecorder()
		h.AuthMiddleware(http.HandlerFunc(durchlassen)).ServeHTTP(w, r)
		return w.Code
	}
	if code := rufen(anfrage(http.MethodGet, "", "")); code != http.StatusUnauthorized {
		t.Errorf("unbekannte Sitzung: %d", code)
	}
	if code := rufen(httptest.NewRequest(http.MethodGet, "/api/tasks", nil)); code != http.StatusUnauthorized {
		t.Errorf("ohne Cookie: %d", code)
	}
	m.GetSessionFunc = func(context.Context, string) (domain.Sitzung, error) { return domain.Sitzung{}, errors.New("weg") }
	if code := rufen(anfrage(http.MethodGet, "", "")); code != http.StatusServiceUnavailable {
		t.Errorf("Datenbank weg: %d, erwartet 503", code)
	}
}
