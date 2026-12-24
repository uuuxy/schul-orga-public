// antragsrecht.go – Die Routen eines einzelnen Antrags (/tasks/{id}/…) lassen nur durch, wer an
// ihm das nötige Recht hat (domain.RechteAmAntrag), statt Routengruppen nach Rolle. Die Listen
// geben jedem Antrag mit, was die Person an ihm darf (Feld „darf“), damit das Frontend dieselben
// Rechte zeigt, die hier gelten.
package tasks

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"slices"
	"strconv"

	"schul-orga/backend/internal/api/auth"
	"schul-orga/backend/internal/api/common"
	"schul-orga/backend/internal/domain"

	"github.com/go-chi/chi/v5"
)

type ctxAntrag struct{}

// Antragsrecht prüft das Recht am Antrag {id} und legt den geladenen Antrag in den Kontext
// (AntragAus). Wer nicht beteiligt ist, bekommt 404 wie bei einem unbekannten Antrag: Niemand
// soll so herausfinden, welche Anträge es gibt. Wer beteiligt ist, aber nicht so, bekommt 403;
// was im jetzigen Stand nicht geht, 409.
func (h *Handler) Antragsrecht(recht domain.Recht) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			antrag, ok := h.antragLaden(w, r)
			if !ok || !RechtPruefen(w, domain.RechteAmAntrag(auth.Person(r), antrag), antrag.Status, recht) {
				return
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxAntrag{}, antrag)))
		})
	}
}

// AntragAus gibt den Antrag, den Antragsrecht für diese Anfrage geladen hat, samt Beteiligungen.
func AntragAus(r *http.Request) *domain.Task {
	antrag, _ := r.Context().Value(ctxAntrag{}).(*domain.Task)
	return antrag
}

// antragLaden liest {id} und lädt den Antrag; schreibt selbst die Fehlerantwort.
func (h *Handler) antragLaden(w http.ResponseWriter, r *http.Request) (*domain.Task, bool) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		common.RespondError(w, http.StatusNotFound, keinAntrag)
		return nil, false
	}
	antrag, err := h.store.GetTaskByID(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		common.RespondError(w, http.StatusNotFound, keinAntrag)
		return nil, false
	}
	if err != nil {
		common.Gescheitert(w, err, "Der Antrag konnte nicht geladen werden.")
		return nil, false
	}
	return antrag, true
}

const keinAntrag = "Diesen Antrag gibt es nicht."

// RechtPruefen schreibt selbst die Fehlerantwort, wenn das Recht fehlt; status ist der Stand
// des Antrags, für die Erklärung bei 409.
func RechtPruefen(w http.ResponseWriter, rechte domain.Rechte, status domain.TaskStatus, recht domain.Recht) bool {
	err := rechte.Pruefen(recht)
	switch {
	case err == nil:
		return true
	case errors.Is(err, domain.ErrNichtBeteiligt):
		common.RespondError(w, http.StatusNotFound, keinAntrag)
	case errors.Is(err, domain.ErrNichtImStand):
		common.RespondError(w, http.StatusConflict, NichtImStand(status))
	default:
		common.RespondError(w, http.StatusForbidden, "Das dürfen Sie an diesem Antrag nicht.")
	}
	return false
}

// NichtImStand erklärt, warum etwas im Stand eines Antrags nicht (mehr) geht.
func NichtImStand(status domain.TaskStatus) string {
	switch {
	case status == domain.StatusWithdrawn:
		return "Die Lehrkraft hat den Antrag zurückgezogen."
	case slices.Contains(domain.Entschieden, status):
		return "Über den Antrag ist schon entschieden."
	case slices.Contains(domain.VorDerEntscheidung, status):
		return "Über den Antrag ist noch nicht entschieden."
	}
	return "Das geht im jetzigen Stand des Antrags nicht."
}

// mitRechten gibt jedem Antrag mit, was p an ihm darf (Feld „darf“).
func mitRechten(p domain.Person, antraege []domain.Task) {
	for i := range antraege {
		antraege[i].Darf = domain.RechteAmAntrag(p, &antraege[i]).Liste()
	}
}
