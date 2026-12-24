// health.go – Die Selbstprüfung. Docker, update.sh und eine Überwachung von außen fragen hier.
package api

import (
	"log/slog"
	"net/http"

	"schul-orga/backend/internal/api/common"
)

// HealthCheck beantwortet GET /api/health. Ohne Datenbank geht nichts, dann mit 503. Der Mailserver
// zählt nicht: Ohne ihn arbeitet alles weiter, und die Mails warten in der Warteschlange.
func (h *Handler) HealthCheck(w http.ResponseWriter, _ *http.Request) {
	if err := h.store.Ping(); err != nil {
		slog.Error("Die Datenbank antwortet nicht", "error", err)
		common.RespondError(w, http.StatusServiceUnavailable, "Die Datenbank antwortet nicht.")
		return
	}
	common.Erledigt(w)
}
