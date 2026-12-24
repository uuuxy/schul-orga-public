// planung_matrix.go – Die Matrix: Klassen, Fächer und Stunden, dazu die Wünsche des Kollegiums.
//
// Lehrkräfte und Schulleitung sehen dieselben Wünsche: Das Kollegium soll sehen, wer sich wo
// eingetragen hat (Entscheidung vom 09.11.2026, docs/OFFEN.md). Eintragen kann jede Lehrkraft nur
// für sich.
package api

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"schul-orga/backend/internal/api/auth"
	"schul-orga/backend/internal/api/common"
	"schul-orga/backend/internal/api/live"
	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/stunden"
)

// HandleGetMatrix: GET /planung/matrix?year= – Klassen, Fächer und die Stunden je Zelle. Die Stunden
// kommen aus der einen Quelle (Paket stunden), die Oberfläche rechnet sie nicht nach.
func (h *Handler) HandleGetMatrix(w http.ResponseWriter, r *http.Request) {
	matrix, err := h.store.GetMatrixData(r.Context(), schuljahrAus(r))
	if err != nil {
		common.Gescheitert(w, err, "Klassen und Fächer konnten nicht geladen werden.")
		return
	}
	matrix.StundenJeZelle = stunden.NeueTafel(matrix).JeZelle()
	common.RespondJSON(w, http.StatusOK, matrix)
}

// HandleGetWuensche: GET /planung/wuensche?year= – für das Kollegium und die Administration.
func (h *Handler) HandleGetWuensche(w http.ResponseWriter, r *http.Request) {
	if auth.Person(r).Rolle != domain.RoleAdmin {
		if _, ok := h.lehrkraft(w, r); !ok {
			return
		}
	}
	wuensche, err := h.store.GetWishes(r.Context(), schuljahrAus(r))
	if err != nil {
		common.Gescheitert(w, err, "Die Wünsche konnten nicht geladen werden.")
		return
	}
	common.RespondJSON(w, http.StatusOK, wuensche)
}

// HandlePostMeinWunsch: POST /planung/meine/wuensche – trägt einen Wunsch ein oder ändert seine Stufe.
func (h *Handler) HandlePostMeinWunsch(w http.ResponseWriter, r *http.Request) {
	wunsch, ok := common.Lies[domain.Wish](w, r)
	if !ok {
		return
	}
	if wunsch.ClassID <= 0 || wunsch.SubjectID == "" || wunsch.Priority < 1 || wunsch.Priority > 3 {
		common.RespondError(w, http.StatusBadRequest, "Ein Wunsch braucht Klasse, Fach und eine der drei Stufen.")
		return
	}
	l, ok := h.schreibendeLehrkraft(w, r, wunsch.SchoolYear)
	if !ok {
		return
	}
	wunsch.UserID = l.ID
	gespeichert, err := h.store.SaveWish(r.Context(), wunsch)
	if err != nil {
		common.Gescheitert(w, err, "Der Wunsch konnte nicht gespeichert werden.")
		return
	}
	h.live.AnAlle(live.Ereignis{Art: live.Wunsch, Inhalt: gespeichert})
	common.RespondJSON(w, http.StatusOK, gespeichert)
}

// HandleDeleteMeinWunsch: DELETE /planung/meine/wuensche/{id}?year=
func (h *Handler) HandleDeleteMeinWunsch(w http.ResponseWriter, r *http.Request) {
	jahr := schuljahrAus(r)
	l, ok := h.schreibendeLehrkraft(w, r, jahr)
	if !ok {
		return
	}
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		err = sql.ErrNoRows
	} else {
		err = h.store.DeleteWish(r.Context(), id, l.ID, jahr)
	}
	switch {
	case errors.Is(err, sql.ErrNoRows):
		common.RespondError(w, http.StatusNotFound, "Diesen Wunsch gibt es nicht mehr.")
	case err != nil:
		common.Gescheitert(w, err, "Der Wunsch konnte nicht gelöscht werden.")
	default:
		h.live.AnAlle(live.Ereignis{Art: live.WunschGeloescht, Inhalt: map[string]int{"id": id}})
		common.Erledigt(w)
	}
}
