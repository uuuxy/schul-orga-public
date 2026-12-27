// task_create.go – einen Antrag einreichen, und beim Ausfüllen sagen, was die Klasse schon vorhat.
package tasks

import (
	"database/sql"
	"errors"
	"net/http"
	"slices"

	"schul-orga/backend/internal/api/auth"
	"schul-orga/backend/internal/api/common"
	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/util"
)

const nichtGespeichert = "Der Antrag konnte nicht gespeichert werden. Bitte versuchen Sie es noch einmal."

// CreateTask nimmt einen Antrag an (POST /api/tasks). Von wem er ist, sagt die Anmeldung, wie die
// Person darin heißt, das Kollegium; den Stand leitet der Store aus den beteiligten Stellen ab.
func (h *Handler) CreateTask(w http.ResponseWriter, r *http.Request) {
	antrag, ok := common.Lies[domain.Task](w, r)
	if !ok {
		return
	}
	antrag.Status = domain.StatusOpen
	antrag.RequestorEmail = auth.Adresse(r)
	person, err := h.store.GetLehrkraft(r.Context(), antrag.RequestorEmail)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		common.Gescheitert(w, err, nichtGespeichert)
		return
	}
	antrag.TeacherCode = domain.KuerzelOderName(person.Kuerzel, antrag.RequestorEmail)

	if err := angabenPruefen(&antrag, nil); err != nil {
		common.RespondError(w, http.StatusBadRequest, err.Error())
		return
	}
	if !h.artGibtEs(w, r, antrag.Category) {
		return
	}
	beteiligte, err := h.beteiligteAmAnfang(r.Context(), antrag)
	if err != nil {
		common.Gescheitert(w, err, nichtGespeichert)
		return
	}

	id, err := h.store.CreateTaskWithAttachments(r.Context(), antrag, anhangIDs(antrag.Attachments), beteiligte)
	switch {
	case errors.Is(err, domain.ErrSchonEingereicht):
		common.RespondJSON(w, http.StatusOK, Eingereicht{ID: id, Bekannt: true})
	case errors.Is(err, domain.ErrAnhangFehlt):
		common.RespondError(w, http.StatusConflict, anhangFehlt)
	case err != nil:
		common.Gescheitert(w, err, nichtGespeichert)
	default:
		// Bestätigung und Anfragen folgen aus dem Verlauf (melder.go), Geaendert stößt den Melder an.
		h.Geaendert()
		common.RespondJSON(w, http.StatusCreated, Eingereicht{ID: id})
	}
}

// artGibtEs antwortet selbst, wenn die Schulleitung die Antragsart umbenannt oder gelöscht hat, während
// jemand das Formular ausfüllte: An ihrem Namen hängt, welche Stellen gefragt werden.
func (h *Handler) artGibtEs(w http.ResponseWriter, r *http.Request, art string) bool {
	arten, err := h.store.GetCategories(r.Context())
	if err != nil {
		common.Gescheitert(w, err, nichtGespeichert)
		return false
	}
	if !slices.ContainsFunc(arten, func(k domain.Category) bool { return k.Name == art }) {
		common.RespondError(w, http.StatusConflict, "Die Antragsart „"+art+"“ gibt es nicht mehr. Bitte wählen Sie oben „Andere Antragsart“.")
		return false
	}
	return true
}

// anhangFehlt: Die Oberfläche lädt die Dateien beim nächsten Versuch neu hoch (antragSenden.svelte.ts).
const anhangFehlt = "Ein Anhang ist nicht mehr da. Bitte senden Sie noch einmal ab."

// CheckDuplicates sagt beim Ausfüllen, was die Klassen um den Termin herum schon vorhaben.
func (h *Handler) CheckDuplicates(w http.ResponseWriter, r *http.Request) {
	task, ok := common.Lies[domain.Task](w, r)
	if !ok {
		return
	}
	task.Class = util.NormalizeClass(task.Class)
	similar, err := h.store.FindSimilarTasks(r.Context(), task)
	if err != nil {
		common.Gescheitert(w, err, "Ähnliche Anträge ließen sich nicht suchen.")
		return
	}

	publicSimilar := make([]domain.PublicTaskDTO, len(similar))
	for i, t := range similar {
		publicSimilar[i] = t.ToPublicDTO()
	}

	common.RespondJSON(w, http.StatusOK, DuplicateCheckResponse{
		SimilarTasks: publicSimilar,
	})
}
