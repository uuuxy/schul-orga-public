package auth

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"schul-orga/backend/internal/config"
	"schul-orga/backend/internal/store"
)

func TestSecurityHeaders(t *testing.T) {
	mockStore := &store.MockStore{}
	cfg := &config.Config{}
	h := NewHandler(mockStore, cfg)

	handler := h.SecurityHeaders(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	csp := w.Header().Get("Content-Security-Policy")

	expectedDirectives := []string{
		// Schriften und Symbole kommen vom eigenen Server, Anfragen gehen nur dorthin.
		"font-src 'self';",
		"connect-src 'self';",
		"object-src 'none'",
		"base-uri 'self'",
		"form-action 'self'",
	}

	for _, directive := range expectedDirectives {
		if !strings.Contains(csp, directive) {
			t.Errorf("CSP missing directive '%s'. Got: %s", directive, csp)
		}
	}
}
