package tasks

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"schul-orga/backend/internal/api/live"
	"schul-orga/backend/internal/config"
	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/mail"
	"schul-orga/backend/internal/store"

	"github.com/go-chi/chi/v5"
)

// mitAntrag legt den Antrag {id} in den Kontext wie Antragsrecht, ohne das Recht zu prüfen.
func mitAntrag(h *Handler) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if antrag, ok := h.antragLaden(w, r); ok {
				next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxAntrag{}, antrag)))
			}
		})
	}
}

func archivRouter(m *store.MockStore) http.Handler {
	h := NewHandler(m, &mail.MockNotifier{}, &config.Config{}, live.NeuerHub())
	r := chi.NewRouter()
	r.With(mitAntrag(h)).Post("/tasks/{id}/archive", h.Archivieren)
	r.Post("/tasks/archive", h.MehrereArchivieren)
	return r
}

func TestArchiveTask_Antworten(t *testing.T) {
	for _, f := range []struct {
		name       string
		gibtEs     bool
		archiviert bool
		code       int
	}{
		{"unbekannt", false, false, http.StatusNotFound},
		{"nicht entschieden oder schon im Archiv", true, false, http.StatusConflict},
		{"entschieden", true, true, http.StatusOK},
	} {
		t.Run(f.name, func(t *testing.T) {
			m := &store.MockStore{
				GetTaskByIDFunc: func(context.Context, int) (*domain.Task, error) {
					if !f.gibtEs {
						return nil, sql.ErrNoRows
					}
					return &domain.Task{ID: 7}, nil
				},
				ArchiveTaskFunc: func(context.Context, int) (bool, error) { return f.archiviert, nil },
			}
			w := httptest.NewRecorder()
			archivRouter(m).ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/tasks/7/archive", nil))
			if w.Code != f.code {
				t.Errorf("Status %d, erwartet %d: %s", w.Code, f.code, w.Body)
			}
		})
	}
}

func TestArchiveTasks_NenntWasNichtInsArchivKam(t *testing.T) {
	m := &store.MockStore{
		// Von drei Nummern liegt nur die zweite danach im Archiv: Die erste ist inzwischen wieder offen.
		ArchiveTasksFunc: func(_ context.Context, ids []int) ([]int, error) { return ids[1:2], nil },
	}
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/tasks/archive", strings.NewReader(`{"ids":[1,2,987654]}`))
	archivRouter(m).ServeHTTP(w, req)
	if erwartet := `{"updated":1,"anders":[1,987654]}`; w.Code != http.StatusOK || strings.TrimSpace(w.Body.String()) != erwartet {
		t.Errorf("Antwort %d %s, erwartet 200 %s", w.Code, w.Body, erwartet)
	}
}
