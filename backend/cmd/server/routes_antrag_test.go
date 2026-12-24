package main

// Sicherheitsnetz für die Rechte je Antrag: Der Store prüft nicht mehr selbst, wer handelt. Jede
// Route unter /api/tasks/{id} muss deshalb durch h.Tasks.Antragsrecht laufen. Der Test geht alle
// diese Routen des echten Routers durch und ruft sie als angemeldete Lehrkraft auf, die am Antrag
// nicht beteiligt ist: Jede muss mit 404 antworten, bevor ein Handler etwas ändert.

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"schul-orga/backend/internal/api"
	"schul-orga/backend/internal/config"
	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/mail"
	"schul-orga/backend/internal/store"
	"schul-orga/backend/internal/util"

	"github.com/go-chi/chi/v5"
)

func TestAntragRoutenPruefenRechte(t *testing.T) {
	const csrf = "csrf-test"
	m := &store.MockStore{}
	m.GetSessionFunc = func(context.Context, string) (domain.Sitzung, error) {
		return domain.Sitzung{Adresse: "fremd@schule.test", Rolle: domain.RoleTeacher, CSRFHash: util.HashToken(csrf), Ablauf: time.Now().Add(time.Hour)}, nil
	}
	m.GetTaskByIDFunc = func(_ context.Context, id int) (*domain.Task, error) {
		return &domain.Task{ID: id, Status: domain.StatusOpen, RequestorEmail: "lk@schule.test", Approvals: []domain.TaskApproval{
			{ID: 3, Role: "Hausmeister", Email: "hm@schule.test", Status: domain.StatusPendingApproval},
		}}, nil
	}
	cfg := &config.Config{}
	cfg.Security.GeneralAPIRateLimit = config.RateLimitConfig{MaxRequests: 1000, Window: time.Minute}
	h := api.NewHandler(m, &mail.MockNotifier{}, cfg)
	r := chi.NewRouter()
	registerAPIRoutes(r, h)

	geprueft := 0
	err := chi.Walk(r, func(methode, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		if !strings.HasPrefix(route, "/api/tasks/{id}") {
			return nil
		}
		geprueft++
		pfad := strings.NewReplacer("{id}", "7", "{role}", "Hausmeister").Replace(route)
		req := httptest.NewRequest(methode, pfad, strings.NewReader(`{"status":"Approved","zustimmung":true}`))
		req.AddCookie(&http.Cookie{Name: "session", Value: "sitzung"})
		req.AddCookie(&http.Cookie{Name: "csrf_token", Value: csrf})
		req.Header.Set("X-CSRF-Token", csrf)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusNotFound {
			t.Errorf("%s %s: %d, erwartet 404 (%s)", methode, route, w.Code, w.Body)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if geprueft < 14 {
		t.Errorf("nur %d Routen unter /api/tasks/{id} gefunden, erwartet alle 14", geprueft)
	}
}
