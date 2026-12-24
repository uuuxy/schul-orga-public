package api

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"schul-orga/backend/internal/store"
)

type pingStore struct {
	store.MockStore
	fehler error
}

func (s *pingStore) Ping() error { return s.fehler }

func TestHealthCheck(t *testing.T) {
	for _, f := range []struct {
		fehler error
		code   int
	}{{nil, http.StatusOK}, {errors.New("db down"), http.StatusServiceUnavailable}} {
		w := httptest.NewRecorder()
		(&Handler{store: &pingStore{fehler: f.fehler}}).HealthCheck(w, httptest.NewRequest(http.MethodGet, "/api/health", nil))
		if w.Code != f.code {
			t.Errorf("Datenbank %v: %d, erwartet %d", f.fehler, w.Code, f.code)
		}
	}
}
