package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"schul-orga/backend/internal/config"
	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/store"
)

// Das Kürzel kommt aus dem Kollegium. Bis 24.12.2026 erfand die Anmeldung eins aus der Adresse und
// trug die Person damit in die Planung ein; jetzt fehlt es, bis die Schulleitung es einträgt.
func TestCheckAuth_Kuerzel(t *testing.T) {
	m := &store.MockStore{}
	m.Lehrkraefte = []domain.Lehrkraft{{ID: 1, Email: "weber@schule.test", Kuerzel: "WEB"}}
	wer := ""
	m.GetSessionFunc = func(context.Context, string) (domain.Sitzung, error) {
		return domain.Sitzung{Adresse: wer, Rolle: domain.RoleTeacher, Ablauf: time.Now().Add(time.Hour)}, nil
	}
	h := NewHandler(m, &config.Config{})
	for adresse, kuerzel := range map[string]string{"weber@schule.test": "WEB", "buero@schule.test": ""} {
		wer = adresse
		r := httptest.NewRequest(http.MethodGet, "/api/auth/check", nil)
		r.AddCookie(&http.Cookie{Name: "session", Value: "x"})
		rr := httptest.NewRecorder()
		h.CheckAuth(rr, r)
		var got AuthCheckResponse
		if err := json.Unmarshal(rr.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if !got.Authenticated || got.Email != adresse || got.Kuerzel != kuerzel {
			t.Errorf("%s: %+v, erwartet Kürzel %q", adresse, got, kuerzel)
		}
	}
	if len(m.Lehrkraefte) != 1 {
		t.Errorf("die Anmeldung trägt niemanden ein: %+v", m.Lehrkraefte)
	}
}

// Die Anmeldeseite zeigt die Domain der Schule hinter dem Namen. Sie steht nur in der Konfiguration
// des Servers, damit die Oberfläche keine Schule kennt.
func TestCheckAuth_NenntDieDomain(t *testing.T) {
	ohne := &config.Config{Security: config.SecurityConfig{DisableAuth: true}}
	mit := &config.Config{Email: config.EmailConfig{MailDomain: "gymnasium.example"}}
	for want, cfg := range map[string]*config.Config{"schule.test": ohne, "gymnasium.example": mit} {
		rr := httptest.NewRecorder()
		NewHandler(&store.MockStore{}, cfg).CheckAuth(rr, httptest.NewRequest(http.MethodGet, "/api/auth/check", nil))
		var got AuthCheckResponse
		if err := json.Unmarshal(rr.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if got.Authenticated || got.Domain != want {
			t.Errorf("%+v, erwartet nur die Domain %q", got, want)
		}
	}
}
