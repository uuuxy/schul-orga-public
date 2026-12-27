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

// Hat die Lehrkraft inzwischen zurückgezogen oder jemand anderes entschieden, bleibt es dabei, und die
// Schulleitung erfährt es. Wie der Antrag aussah, als sie entschied, sagt bisher.
func TestUpdateTaskStatus_InzwischenGibt409(t *testing.T) {
	for grund, satz := range map[error]string{
		domain.ErrWithdrawn:        "zurückgezogen",
		domain.ErrInzwischenAnders: "Jemand anderes hat den Antrag inzwischen entschieden",
	} {
		var gesehen domain.TaskStatus
		m := &store.MockStore{
			GetTaskByIDFunc: func(context.Context, int) (*domain.Task, error) {
				return &domain.Task{ID: 3, Status: domain.StatusOpen}, nil
			},
			UpdateTaskStatusFunc: func(_ context.Context, _ int, bisher, _ domain.TaskStatus, _, _ string) error {
				gesehen = bisher
				return fmt.Errorf("UpdateTaskStatus: %w", grund)
			},
		}
		w := httptest.NewRecorder()
		statusRouter(m).ServeHTTP(w, httptest.NewRequest(http.MethodPatch, "/tasks/3/status", strings.NewReader(`{"bisher":"PendingApproval","status":"Approved"}`)))
		if w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), satz) || gesehen != domain.StatusPendingApproval {
			t.Errorf("%v: Antwort %d %s, gesehen %q", grund, w.Code, w.Body, gesehen)
		}
	}
}

// Die Sammel-Entscheidung meldet, wie viele Anträge sich geändert haben und welche inzwischen anders
// dastehen. Mails schickt sie keine: Sie folgen aus dem Verlauf, und nur geänderte Anträge bekommen
// ein Ereignis. Ohne Anträge ist die Anfrage falsch, etwa aus einem Fenster von vor einem Update.
func TestUpdateTasksStatus_NurGeaenderte(t *testing.T) {
	var gesehen map[int]domain.TaskStatus
	m := &store.MockStore{
		UpdateTasksStatusFunc: func(_ context.Context, bisher map[int]domain.TaskStatus, _ domain.TaskStatus, _, _ string) (geaendert, anders []int, err error) {
			gesehen = bisher
			return []int{2}, []int{1, 3}, nil
		},
	}
	for anfrage, erwartet := range map[string]string{
		`{"antraege":{"1":"Open","2":"PendingApproval","3":"Rejected"},"status":"Approved"}`: `{"updated":1,"anders":[1,3]}`,
		`{"ids":[1,2,3],"status":"Approved"}`:                                                `{"error":"Es ist kein Antrag ausgewählt. Bitte laden Sie die Seite neu."}`,
	} {
		w := httptest.NewRecorder()
		statusRouter(m).ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/tasks/status", strings.NewReader(anfrage)))
		if got := strings.TrimSpace(w.Body.String()); got != erwartet {
			t.Errorf("%s: %d %s, erwartet %s", anfrage, w.Code, got, erwartet)
		}
	}
	if len(gesehen) != 3 || gesehen[2] != domain.StatusPendingApproval || gesehen[3] != domain.StatusRejected {
		t.Errorf("an den Store: %v", gesehen)
	}
}

// Ein doppelter Klick auf „Genehmigen“: Der zweite Wechsel ändert nichts und schickt der
// Lehrkraft keine zweite Mail.
func TestUpdateTaskStatus_UnveraendertOhneMail(t *testing.T) {
	m := &store.MockStore{
		GetTaskByIDFunc: func(context.Context, int) (*domain.Task, error) {
			return &domain.Task{ID: 3, Status: domain.StatusApproved, RequestorEmail: "lk@schule.test"}, nil
		},
		UpdateTaskStatusFunc: func(context.Context, int, domain.TaskStatus, domain.TaskStatus, string, string) error {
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
