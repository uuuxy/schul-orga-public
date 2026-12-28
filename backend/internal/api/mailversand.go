// mailversand.go – Gehen die E-Mails noch hinaus? Ohne sie erfährt keine Stelle, dass sie gefragt ist, und
// der Wächter auf dem Server (waechter.sh) schreibt über dasselbe Versandkonto.
package api

import (
	"net/http"

	"schul-orga/backend/internal/api/common"
)

// HandleGetMailversand: GET /mailversand – für den Hinweis über den Anträgen.
func (h *Handler) HandleGetMailversand(w http.ResponseWriter, r *http.Request) {
	stau, err := h.store.Mailstau(r.Context())
	if err != nil {
		common.Gescheitert(w, err, "Der Versand der E-Mails konnte nicht geprüft werden.")
		return
	}
	common.RespondJSON(w, http.StatusOK, stau)
}
