// zuteilung_handler.go – Zuteilungen im Cockpit: lesen, von Hand setzen, entfernen.
//
// Eine Zuteilung legt keinen Wunsch an und verändert keinen (domain.Zuteilung). Live erfährt
// nur das Cockpit davon; Lehrkräfte sehen Zuteilungen erst nach der Veröffentlichung.
package api

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"schul-orga/backend/internal/api/common"
	"schul-orga/backend/internal/api/live"
	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/store"
)

// zuteilungAnfrage nennt die Lehrkraft mit ihrem Kürzel.
type zuteilungAnfrage struct {
	SchoolYear  string `json:"school_year"`
	ClassID     int    `json:"class_id"`
	SubjectID   string `json:"subject_id"`
	UserKuerzel string `json:"user_kuerzel"`
}

// HandleGetZuteilungen: GET /planung/zuteilungen?year=
func (h *Handler) HandleGetZuteilungen(w http.ResponseWriter, r *http.Request) {
	liste, err := h.store.GetZuteilungen(r.Context(), schuljahrAus(r))
	if err != nil {
		common.Gescheitert(w, err, "Die Zuteilungen konnten nicht geladen werden.")
		return
	}
	common.RespondJSON(w, http.StatusOK, liste)
}

// HandlePostZuteilung: POST /planung/zuteilungen – teilt eine Lehrkraft von Hand zu. Eine
// vorgeschlagene Zuteilung derselben Lehrkraft in derselben Zelle wird damit fest.
func (h *Handler) HandlePostZuteilung(w http.ResponseWriter, r *http.Request) {
	z, ok := h.leseZuteilung(w, r)
	if !ok {
		return
	}
	saved, err := h.store.SaveZuteilung(r.Context(), z)
	if err != nil {
		common.Gescheitert(w, err, "Die Zuteilung konnte nicht gespeichert werden.")
		return
	}
	h.live.AnAdministration(live.Ereignis{Art: live.Zuteilung, Inhalt: saved})
	common.RespondJSON(w, http.StatusCreated, saved)
}

// HandleDeleteZuteilung: DELETE /planung/zuteilungen/{id}
func (h *Handler) HandleDeleteZuteilung(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		err = store.ErrZuteilungFehlt
	} else {
		_, err = h.store.DeleteZuteilung(r.Context(), id)
	}
	switch {
	case errors.Is(err, store.ErrZuteilungFehlt):
		common.RespondError(w, http.StatusNotFound, "Diese Zuteilung gibt es nicht mehr.")
	case err != nil:
		common.Gescheitert(w, err, "Die Zuteilung konnte nicht entfernt werden.")
	default:
		h.live.AnAdministration(live.Ereignis{Art: live.ZuteilungGeloescht, Inhalt: map[string]int{"id": id}})
		common.Erledigt(w)
	}
}

// leseZuteilung prüft die Anfrage und antwortet bei Fehlern selbst.
func (h *Handler) leseZuteilung(w http.ResponseWriter, r *http.Request) (domain.Zuteilung, bool) {
	a, ok := common.Lies[zuteilungAnfrage](w, r)
	if !ok || !pruefeSchuljahr(w, a.SchoolYear) {
		return domain.Zuteilung{}, false
	}
	if a.ClassID <= 0 || a.SubjectID == "" || a.UserKuerzel == "" {
		common.RespondError(w, http.StatusBadRequest, "Eine Zuteilung braucht Klasse, Fach und Lehrkraft.")
		return domain.Zuteilung{}, false
	}
	l, err := h.store.GetLehrkraftNachKuerzel(r.Context(), a.UserKuerzel)
	if errors.Is(err, sql.ErrNoRows) {
		common.RespondError(w, http.StatusBadRequest, "Die Lehrkraft "+a.UserKuerzel+" gibt es im Kollegium nicht mehr.")
		return domain.Zuteilung{}, false
	}
	if err != nil {
		common.Gescheitert(w, err, "Die Lehrkraft konnte nicht nachgeschlagen werden.")
		return domain.Zuteilung{}, false
	}
	return domain.Zuteilung{SchoolYear: a.SchoolYear, ClassID: a.ClassID, SubjectID: a.SubjectID,
		UserID: l.ID, Herkunft: domain.HerkunftHand}, true
}
