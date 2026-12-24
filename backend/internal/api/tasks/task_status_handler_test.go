package tasks

import (
	"context"
	"fmt"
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

func statusRouter(m *store.MockStore) http.Handler {
	h := NewHandler(m, &mail.MockNotifier{}, &config.Config{}, live.NeuerHub())
	r := chi.NewRouter()
	r.With(mitAntrag(h)).Patch("/tasks/{id}/status", h.Entscheiden)
	r.Post("/tasks/status", h.MehrereEntscheiden)
	return r
}

func TestUpdateTaskStatus_ZurueckgezogenGibt409(t *testing.T) {
	m := &store.MockStore{
		GetTaskByIDFunc: func(context.Context, int) (*domain.Task, error) {
			return &domain.Task{ID: 3, Status: domain.StatusWithdrawn}, nil
		},
		UpdateTaskStatusFunc: func(context.Context, int, domain.TaskStatus, string, string) error {
			return fmt.Errorf("UpdateTaskStatus: %w", domain.ErrWithdrawn)
		},
	}
	w := httptest.NewRecorder()
	statusRouter(m).ServeHTTP(w, httptest.NewRequest(http.MethodPatch, "/tasks/3/status", strings.NewReader(`{"status":"Approved"}`)))
	if w.Code != http.StatusConflict {
		t.Errorf("Status %d, erwartet 409: %s", w.Code, w.Body)
	}
}

// Die Sammel-Entscheidung meldet nur die Anträge, die sich geändert haben. Mails schickt sie
// keine: Sie folgen aus dem Verlauf, und nur geänderte Anträge bekommen ein Ereignis.
func TestUpdateTasksStatus_NurGeaenderte(t *testing.T) {
	m := &store.MockStore{
		// Von 1, 2, 3 ändert sich nur 2 (etwa weil 1 und 3 zurückgezogen sind).
		UpdateTasksStatusFunc: func(_ context.Context, ids []int, _ domain.TaskStatus, _, _ string) ([]int, error) {
			return []int{2}, nil
		},
	}
	w := httptest.NewRecorder()
	statusRouter(m).ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/tasks/status", strings.NewReader(`{"ids":[1,2,3],"status":"Approved"}`)))
	if w.Code != http.StatusOK || strings.TrimSpace(w.Body.String()) != `{"updated":1}` {
		t.Errorf("Antwort %d %s, erwartet 200 {\"updated\":1}", w.Code, w.Body)
	}
}

// Ein doppelter Klick auf „Genehmigen“: Der zweite Wechsel ändert nichts und schickt der
// Lehrkraft keine zweite Mail.
func TestUpdateTaskStatus_UnveraendertOhneMail(t *testing.T) {
	m := &store.MockStore{
		GetTaskByIDFunc: func(context.Context, int) (*domain.Task, error) {
			return &domain.Task{ID: 3, Status: domain.StatusApproved, RequestorEmail: "lk@schule.test"}, nil
		},
		UpdateTaskStatusFunc: func(context.Context, int, domain.TaskStatus, string, string) error {
			return fmt.Errorf("UpdateTaskStatus: %w", domain.ErrUnveraendert)
		},
	}
	gemailt := 0
	n := &mail.MockNotifier{SendenFunc: func(string, mail.Nachricht) error {
		gemailt++
		return nil
	}}
	h := NewHandler(m, n, &config.Config{}, live.NeuerHub())
	r := chi.NewRouter()
	r.With(mitAntrag(h)).Patch("/tasks/{id}/status", h.Entscheiden)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPatch, "/tasks/3/status", strings.NewReader(`{"status":"Approved"}`)))
	if w.Code != http.StatusOK || gemailt != 0 {
		t.Errorf("Status %d, %d Mails; erwartet 200 und keine Mail", w.Code, gemailt)
	}
}
