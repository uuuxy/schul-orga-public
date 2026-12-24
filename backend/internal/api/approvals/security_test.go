package approvals

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"schul-orga/backend/internal/domain"

	"github.com/go-chi/chi/v5"
)

func TestGetTaskByToken_SecurityHeaders(t *testing.T) {
	h, mockStore, _ := setupTestApprovalsHandler()

	mockStore.GetApprovalByTokenFunc = func(ctx context.Context, token string) (*domain.TaskApproval, error) {
		return &domain.TaskApproval{TaskID: 1, Role: "Zweigleitung"}, nil
	}
	mockStore.GetTaskByIDFunc = func(ctx context.Context, id int) (*domain.Task, error) {
		return &domain.Task{ID: id, Title: "Test"}, nil
	}

	r := chi.NewRouter()
	r.Get("/approve/{token}", h.AntragZumLink)

	req := httptest.NewRequest("GET", "/approve/valid-token", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected 200, got %d", w.Code)
	}

	if w.Header().Get("Cache-Control") != "no-store, no-cache, must-revalidate, max-age=0" {
		t.Errorf("Missing or incorrect Cache-Control header: got %s", w.Header().Get("Cache-Control"))
	}
	if w.Header().Get("Pragma") != "no-cache" {
		t.Errorf("Missing Pragma header: got %s", w.Header().Get("Pragma"))
	}
	if w.Header().Get("Expires") != "0" {
		t.Errorf("Missing Expires header: got %s", w.Header().Get("Expires"))
	}
}

// Die Stelle sieht über ihren Link denselben Verlauf wie Lehrkraft und Schulleitung, aber keine
// Adressen und keine internen Notizen.
func TestGetTaskByToken_VerlaufOhneAdressen(t *testing.T) {
	h, mockStore, _ := setupTestApprovalsHandler()
	mockStore.GetApprovalByTokenFunc = func(ctx context.Context, token string) (*domain.TaskApproval, error) {
		return &domain.TaskApproval{TaskID: 1, Role: "Hausmeister"}, nil
	}
	mockStore.GetTaskByIDFunc = func(ctx context.Context, id int) (*domain.Task, error) {
		return &domain.Task{ID: id, Title: "Sportfest", RequestorEmail: "lk@schule.test", InternalNotes: "nur intern",
			Verlauf: []domain.Ereignis{
				{Art: domain.EreignisEingereicht, Wer: "lk@schule.test"},
				{Art: domain.EreignisEinwand, Stelle: "Technik", Text: "Beamer fehlt", Wer: "technik@schule.test"},
			}}, nil
	}

	r := chi.NewRouter()
	r.Get("/approve/{token}", h.AntragZumLink)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/approve/link", nil))

	body := w.Body.String()
	if w.Code != http.StatusOK || !strings.Contains(body, `{"art":"einwand","stelle":"Technik","text":"Beamer fehlt"}`) {
		t.Errorf("Verlauf fehlt: %d %s", w.Code, body)
	}
	for _, verboten := range []string{"lk@schule.test", "technik@schule.test", "nur intern"} {
		if strings.Contains(body, verboten) {
			t.Errorf("Antwort enthält %q", verboten)
		}
	}
}
