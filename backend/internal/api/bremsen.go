// bremsen.go – Wie viel jemand in einem Zeitraum laden und einreichen darf. Die Anmeldung selbst
// bremst api/auth.
package api

import (
	"net/http"

	"schul-orga/backend/internal/api/auth"
	"schul-orga/backend/internal/api/common"
	"schul-orga/backend/internal/config"
	"schul-orga/backend/internal/util"
)

// GeneralRateLimit begrenzt alle Anfragen zusammen.
func (h *Handler) GeneralRateLimit(next http.Handler) http.Handler {
	return h.gebremst("laden", h.config.Security.GeneralAPIRateLimit, next)
}

// TaskCreateRateLimit begrenzt Einreichen und Hochladen.
func (h *Handler) TaskCreateRateLimit(next http.Handler) http.Handler {
	return h.gebremst("einreichen", h.config.Security.TaskCreateRateLimit, next)
}

// ohneAnmeldung: Was niemandem zuzuordnen ist, zählt je Internetadresse, und aus der Schule kommen
// alle über dieselbe. Deshalb gilt dort das Zehnfache.
const ohneAnmeldung = 10

func (h *Handler) gebremst(was string, grenze config.RateLimitConfig, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		wer, hier := auth.Adresse(r), grenze
		if wer == "" {
			wer = util.GetClientIP(r, h.config.Security.TrustProxy)
			hier.MaxRequests *= ohneAnmeldung
		}
		if !common.ZuViele(w, was, wer, hier) {
			next.ServeHTTP(w, r)
		}
	})
}
