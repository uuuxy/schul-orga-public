package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"schul-orga/backend/internal/api/auth"
	"schul-orga/backend/internal/config"
)

// Hinter einer Adresse sitzt die ganze Schule: Wer viel lädt, bremst nur sich selbst.
func TestGebremstWirdJePerson(t *testing.T) {
	cfg := &config.Config{}
	cfg.Security.GeneralAPIRateLimit = config.RateLimitConfig{MaxRequests: 2, Window: time.Hour}
	h := (&Handler{config: cfg}).GeneralRateLimit(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	laden := func(wer string, mal int) (gebremst int) {
		for range mal {
			r := httptest.NewRequest(http.MethodGet, "/api/tasks", nil)
			if wer != "" {
				r = r.WithContext(context.WithValue(r.Context(), auth.CtxUserEmail, wer))
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code == http.StatusTooManyRequests {
				gebremst++
			}
		}
		return gebremst
	}
	for _, f := range []struct {
		wer                string
		anfragen, gebremst int
	}{{"anna@schule.test", 5, 3}, {"bernd@schule.test", 2, 0}, {"", 21, 1}} {
		if got := laden(f.wer, f.anfragen); got != f.gebremst {
			t.Errorf("%q, %d Anfragen: %d gebremst, erwartet %d", f.wer, f.anfragen, got, f.gebremst)
		}
	}
}
