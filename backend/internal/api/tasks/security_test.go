package tasks

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"schul-orga/backend/internal/api/live"
	"schul-orga/backend/internal/config"
	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/mail"
	"schul-orga/backend/internal/store"

	"github.com/go-chi/chi/v5"
)

func TestGetTaskByTrackingToken_SecurityHeaders(t *testing.T) {
	mockStore := &store.MockStore{}
	mockNotifier := &mail.MockNotifier{}
	cfg := &config.Config{}
	sse := live.NeuerHub()

	h := NewHandler(mockStore, mockNotifier, cfg, sse)

	mockStore.GetTaskByTrackingTokenFunc = func(ctx context.Context, token string) (*domain.Task, error) {
		return &domain.Task{ID: 1, Title: "Test"}, nil
	}

	r := chi.NewRouter()
	r.Get("/tasks/track/{token}", h.AntragZumStatusLink)

	req := httptest.NewRequest("GET", "/tasks/track/valid-token", nil)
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
