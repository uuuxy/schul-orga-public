// stellen.go – Die Schulleitung beteiligt Stellen an einem Antrag und nimmt sie wieder heraus,
// vor der Entscheidung (domain.RechtBeteiligen). Den Antrag samt Beteiligungen hat
// tasks.Antragsrecht geladen; die Anfrage-Mail folgt aus dem Verlauf (tasks/melder.go).
package approvals

import (
	"errors"
	"net/http"

	"schul-orga/backend/internal/api/auth"
	"schul-orga/backend/internal/api/common"
	"schul-orga/backend/internal/api/tasks"
	"schul-orga/backend/internal/domain"
)

// Stelle: wen die Schulleitung beteiligen kann. Rolle ist der Name am Antrag, bei einem Zweig
// „Zweigleitung Gymnasium“.
type Stelle struct {
	domain.Department
	Rolle string `json:"rolle"`
}

// Stellen: GET /stellen für den Dialog „Stellen beteiligen“, erst die Stellen, dann die Zweige. Die
// Zweigleitung ohne eigene Adresse fehlt: Für sie stehen die Zweige da.
func (h *Handler) Stellen(w http.ResponseWriter, r *http.Request) {
	abteilungen, err := h.store.GetDepartments(r.Context())
	if err != nil {
		common.Gescheitert(w, err, "Die Stellen konnten nicht geladen werden.")
		return
	}
	stellen, zweige := []Stelle{}, []Stelle{}
	for _, d := range abteilungen {
		switch {
		case d.Art == domain.ArtZweig:
			zweige = append(zweige, Stelle{d, d.Rolle()})
		case d.ID != domain.StelleZweigleitung || d.ManagerEmail != "":
			stellen = append(stellen, Stelle{d, d.Rolle()})
		}
	}
	common.RespondJSON(w, http.StatusOK, append(stellen, zweige...))
}

// Beteiligungen: GET /tasks/{id}/approvals.
func (h *Handler) Beteiligungen(w http.ResponseWriter, r *http.Request) {
	common.RespondJSON(w, http.StatusOK, tasks.AntragAus(r).Approvals)
}

// Beteiligen: POST /tasks/{id}/approvals, auf demselben Weg wie die Stellen beim Einreichen
// (tasks.Beteiligung): mit Person und Vertretung aus den Einstellungen.
func (h *Handler) Beteiligen(w http.ResponseWriter, r *http.Request) {
	eingabe, ok := common.Lies[struct {
		Stelle string `json:"stelle"`
	}](w, r)
	if !ok {
		return
	}
	antrag := tasks.AntragAus(r)
	stelle, ok := h.stelleZumBeteiligen(w, r, antrag, eingabe.Stelle)
	if !ok {
		return
	}
	beteiligung, err := h.antraege.Beteiligung(antrag.ID, *stelle)
	if errors.Is(err, tasks.ErrStelleOhneAdresse) {
		common.RespondError(w, http.StatusBadRequest, "„"+stelle.Rolle()+"“ hat keine Adresse. Tragen Sie sie unter Einstellungen → Abteilungen ein.")
		return
	}
	if err == nil {
		err = h.store.CreateTaskApproval(r.Context(), beteiligung, auth.Adresse(r))
	}
	h.geaendert(w, err, "Die Stelle konnte nicht beteiligt werden.")
}

// Entfernen: DELETE /tasks/{id}/approvals/{role}.
func (h *Handler) Entfernen(w http.ResponseWriter, r *http.Request) {
	err := h.store.DeleteTaskApproval(r.Context(), tasks.AntragAus(r).ID, common.Pfadteil(r, "role"), auth.Adresse(r))
	h.geaendert(w, err, "Die Stelle konnte nicht entfernt werden.")
}

// geaendert antwortet, wenn sich die Stellen am Antrag geändert haben oder nicht ändern ließen.
func (h *Handler) geaendert(w http.ResponseWriter, err error, sonst string) {
	switch {
	case errors.Is(err, domain.ErrNotEditable):
		common.RespondError(w, http.StatusConflict, "Über den Antrag ist schon entschieden, an den Stellen ändert sich nichts mehr.")
	case err != nil:
		common.Gescheitert(w, err, sonst)
	default:
		h.antraege.Geaendert()
		common.Erledigt(w)
	}
}

// stelleZumBeteiligen lädt die Stelle und schreibt selbst die Fehlerantwort: unbekannt (400), schon
// beteiligt (409), nicht geladen (500).
func (h *Handler) stelleZumBeteiligen(w http.ResponseWriter, r *http.Request, antrag *domain.Task, id string) (*domain.Department, bool) {
	stelle, err := h.store.GetDepartmentByID(r.Context(), id)
	if err != nil {
		common.Gescheitert(w, err, "Die Stelle konnte nicht beteiligt werden.")
		return nil, false
	}
	if stelle == nil {
		common.RespondError(w, http.StatusBadRequest, "Diese Stelle gibt es nicht mehr. Bitte laden Sie die Seite neu.")
		return nil, false
	}
	if domain.HatStelle(antrag.Approvals, stelle.Rolle()) {
		common.RespondError(w, http.StatusConflict, "„"+stelle.Rolle()+"“ ist schon beteiligt.")
		return nil, false
	}
	return stelle, true
}
