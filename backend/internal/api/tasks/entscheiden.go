// entscheiden.go – Die Schulleitung entscheidet über Anträge oder öffnet sie wieder, einen oder
// mehrere auf einmal. Die Mails folgen aus dem Verlauf (melder.go).
package tasks

import (
	"errors"
	"net/http"
	"slices"

	"schul-orga/backend/internal/api/auth"
	"schul-orga/backend/internal/api/common"
	"schul-orga/backend/internal/domain"
)

// entscheidung: Status und Begründung, und wie der Antrag aussah, als die Schulleitung entschied. Bei
// mehreren steht das in Antraege, zu jeder Nummer. Hat inzwischen jemand anderes entschieden, bleibt es
// dabei (domain.ErrInzwischenAnders).
type entscheidung struct {
	Bisher   domain.TaskStatus         `json:"bisher"`
	Antraege map[int]domain.TaskStatus `json:"antraege"`
	Status   domain.TaskStatus         `json:"status"`
	Reason   string                    `json:"reason"`
}

// sammelantwort: wie viele Anträge sich geändert haben, und welche so bleiben, weil sie inzwischen
// anders dastehen.
type sammelantwort struct {
	Updated int   `json:"updated"`
	Anders  []int `json:"anders"`
}

// entscheidungLesen schreibt selbst die Fehlerantwort. Genehmigt, abgelehnt und wieder offen setzt
// die Schulleitung, alles andere ergibt sich (domain.VorDerEntscheidung).
func entscheidungLesen(w http.ResponseWriter, r *http.Request) (entscheidung, bool) {
	e, ok := common.Lies[entscheidung](w, r)
	if ok && !slices.Contains([]domain.TaskStatus{domain.StatusOpen, domain.StatusApproved, domain.StatusRejected}, e.Status) {
		common.RespondError(w, http.StatusBadRequest, "Diese Entscheidung gibt es nicht.")
		return e, false
	}
	return e, ok
}

// Entscheiden: PATCH /tasks/{id}/status. Dieselbe Entscheidung noch einmal, etwa nach einem
// doppelten Klick, gilt als gespeichert.
func (h *Handler) Entscheiden(w http.ResponseWriter, r *http.Request) {
	e, ok := entscheidungLesen(w, r)
	if !ok {
		return
	}
	err := h.store.UpdateTaskStatus(r.Context(), AntragAus(r).ID, e.Bisher, e.Status, e.Reason, auth.Adresse(r))
	switch {
	case errors.Is(err, domain.ErrUnveraendert):
	case errors.Is(err, domain.ErrInzwischenAnders):
		common.RespondError(w, http.StatusConflict, "Jemand anderes hat den Antrag inzwischen entschieden oder wieder geöffnet. Bitte sehen Sie ihn sich noch einmal an.")
		return
	case errors.Is(err, domain.ErrWithdrawn):
		common.RespondError(w, http.StatusConflict, "Die Lehrkraft hat den Antrag zurückgezogen. Er lässt sich nicht mehr entscheiden oder wieder öffnen.")
		return
	case err != nil:
		common.Gescheitert(w, err, "Die Entscheidung konnte nicht gespeichert werden.")
		return
	default:
		h.Geaendert()
	}
	common.Erledigt(w)
}

// MehrereEntscheiden: POST /tasks/status.
func (h *Handler) MehrereEntscheiden(w http.ResponseWriter, r *http.Request) {
	e, ok := entscheidungLesen(w, r)
	if !ok {
		return
	}
	if len(e.Antraege) == 0 {
		common.RespondError(w, http.StatusBadRequest, "Es ist kein Antrag ausgewählt. Bitte laden Sie die Seite neu.")
		return
	}
	geaendert, anders, err := h.store.UpdateTasksStatus(r.Context(), e.Antraege, e.Status, e.Reason, auth.Adresse(r))
	if err != nil {
		common.Gescheitert(w, err, "Die Entscheidungen konnten nicht gespeichert werden.")
		return
	}
	if len(geaendert) > 0 {
		h.Geaendert()
	}
	common.RespondJSON(w, http.StatusOK, sammelantwort{Updated: len(geaendert), Anders: anders})
}
