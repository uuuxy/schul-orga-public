// archive.go – Entschiedene Anträge ins Archiv legen und herausholen (Regel: store/archivieren.go).
package tasks

import (
	"database/sql"
	"errors"
	"net/http"

	"schul-orga/backend/internal/api/common"
)

// Archivieren: POST /tasks/{id}/archive.
func (h *Handler) Archivieren(w http.ResponseWriter, r *http.Request) {
	archiviert, err := h.store.ArchiveTask(r.Context(), AntragAus(r).ID)
	if err != nil {
		common.Gescheitert(w, err, "Der Antrag konnte nicht archiviert werden.")
		return
	}
	if !archiviert {
		common.RespondError(w, http.StatusConflict, "Archivieren lässt sich nur ein entschiedener Antrag, der noch nicht im Archiv liegt.")
		return
	}
	h.Geaendert()
	common.Erledigt(w)
}

// MehrereArchivieren: POST /tasks/archive. Was inzwischen wieder offen ist, bleibt es; die Antwort nennt es.
func (h *Handler) MehrereArchivieren(w http.ResponseWriter, r *http.Request) {
	eingabe, ok := common.Lies[struct {
		IDs []int `json:"ids"`
	}](w, r)
	if !ok {
		return
	}
	archiviert, err := h.store.ArchiveTasks(r.Context(), eingabe.IDs)
	if err != nil {
		common.Gescheitert(w, err, "Die Anträge konnten nicht archiviert werden.")
		return
	}
	if len(archiviert) > 0 {
		h.Geaendert()
	}
	common.RespondJSON(w, http.StatusOK, sammelantwort{Updated: len(archiviert), Anders: ohne(eingabe.IDs, archiviert)})
}

// AusDemArchiv: POST /tasks/{id}/unarchive.
func (h *Handler) AusDemArchiv(w http.ResponseWriter, r *http.Request) {
	err := h.store.UnarchiveTask(r.Context(), AntragAus(r).ID)
	if errors.Is(err, sql.ErrNoRows) {
		common.RespondError(w, http.StatusConflict, "Der Antrag liegt nicht mehr im Archiv.")
		return
	}
	if err != nil {
		common.Gescheitert(w, err, "Der Antrag konnte nicht aus dem Archiv geholt werden.")
		return
	}
	h.Geaendert()
	common.Erledigt(w)
}
