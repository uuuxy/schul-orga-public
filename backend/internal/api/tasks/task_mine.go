// task_mine.go – „Meine Anträge": die eigenen Anträge der angemeldeten Lehrkraft.
package tasks

import (
	"errors"
	"net/http"

	"schul-orga/backend/internal/api/auth"
	"schul-orga/backend/internal/api/common"
	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/util"
)

// myTasksLimit begrenzt die Liste; mehr als ein paar Dutzend Anträge im Jahr
// stellt kaum jemand.
const myTasksLimit = 100

// GetMyTasks liefert der angemeldeten Lehrkraft ihre eigenen Anträge.
//
// Die Liste zeigt dieselben Felder wie der Status-Link (PublicTaskDTO) und den Verlauf, wie
// ihn auch die Stellen sehen (BeteiligtenTaskDTO): keine internen Notizen, keine Adressen.
func (h *Handler) GetMyTasks(w http.ResponseWriter, r *http.Request) {
	email := auth.Adresse(r)
	if email == "" {
		common.RespondError(w, http.StatusUnauthorized, "Nicht angemeldet")
		return
	}

	tasks, err := h.store.GetTasksByRequestor(r.Context(), email, myTasksLimit)
	if err != nil {
		common.Gescheitert(w, err, "Ihre Anträge konnten nicht geladen werden.")
		return
	}

	result := make([]domain.BeteiligtenTaskDTO, 0, len(tasks))
	for i := range tasks {
		result = append(result, tasks[i].ToBeteiligtenDTO(domain.RechteAmAntrag(auth.Person(r), &tasks[i])))
	}
	util.SetNoCacheHeaders(w)
	common.RespondJSON(w, http.StatusOK, result)
}

// WithdrawMyTask zieht einen eigenen, noch nicht entschiedenen Antrag zurück
// (POST /api/tasks/{id}/withdraw). Wer das darf, hat Antragsrecht schon geprüft; der Store
// sichert nur noch ab, dass inzwischen niemand entschieden hat.
func (h *Handler) WithdrawMyTask(w http.ResponseWriter, r *http.Request) {
	antrag := AntragAus(r)
	err := h.store.UpdateTaskStatus(r.Context(), antrag.ID, antrag.Status, domain.StatusWithdrawn, "", auth.Adresse(r))
	switch {
	case errors.Is(err, domain.ErrNotEditable):
		common.RespondError(w, http.StatusConflict, "Über den Antrag ist schon entschieden.")
		return
	case err != nil && !errors.Is(err, domain.ErrWithdrawn): // schon zurückgezogen ist gut so
		common.Gescheitert(w, err, "Der Antrag konnte nicht zurückgezogen werden.")
		return
	}
	h.Geaendert()
	common.Erledigt(w)
}
