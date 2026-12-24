// freigaben.go – „Meine Freigaben“: Eine Stelle sieht angemeldet die Anträge, an denen sie
// beteiligt ist, und antwortet dort wie über den Link aus der Mail, nur ohne Frist.
package approvals

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"

	"schul-orga/backend/internal/api/auth"
	"schul-orga/backend/internal/api/common"
	"schul-orga/backend/internal/api/tasks"
	"schul-orga/backend/internal/domain"
)

// meineFreigabenHoechstens begrenzt die Liste; ältere Anfragen fallen hinten heraus.
const meineFreigabenHoechstens = 200

// antwort einer Stelle: Zustimmung (Text freiwillig) oder Einwand (mit Begründung).
type antwort struct {
	Zustimmung bool   `json:"zustimmung"`
	Text       string `json:"text"`
}

// pruefen schreibt selbst die Fehlerantwort, wenn einem Einwand die Begründung fehlt.
func (a *antwort) pruefen(w http.ResponseWriter) bool {
	a.Text = strings.TrimSpace(a.Text)
	if !a.Zustimmung && a.Text == "" {
		common.RespondError(w, http.StatusBadRequest, "Bitte begründen Sie Ihren Einwand.")
		return false
	}
	return true
}

func (a antwort) status() domain.TaskStatus {
	if a.Zustimmung {
		return domain.StatusApproved
	}
	return domain.StatusRejected
}

// MeineFreigaben gibt die Anträge, an denen die angemeldete Adresse beteiligt ist, je mit der
// eigenen Beteiligung.
func (h *Handler) MeineFreigaben(w http.ResponseWriter, r *http.Request) {
	freigaben, err := h.store.MeineFreigaben(r.Context(), auth.Adresse(r), meineFreigabenHoechstens)
	if err != nil {
		common.Gescheitert(w, err, "Die Freigaben konnten nicht geladen werden.")
		return
	}
	antraege := make([]domain.BeteiligtenTaskDTO, 0, len(freigaben))
	for _, f := range freigaben {
		dto := f.Antrag.ToBeteiligtenDTO(domain.RechteAmAntrag(auth.Person(r), &f.Antrag))
		dto.Beteiligung = f.Beteiligung.ToBeteiligungDTO()
		antraege = append(antraege, dto)
	}
	common.RespondJSON(w, http.StatusOK, antraege)
}

// AntwortAlsStelle: POST /tasks/{id}/antwort. Dass die Stelle antworten darf, hat
// tasks.Antragsrecht geprüft (domain.RechtAntworten). Sie antwortet zu jeder ihrer Beteiligungen,
// die zustimmen muss; meist ist es eine.
func (h *Handler) AntwortAlsStelle(w http.ResponseWriter, r *http.Request) {
	a, ok := common.Lies[antwort](w, r)
	if !ok || !a.pruefen(w) {
		return
	}
	h.antworten(w, r, domain.BeteiligtAm(auth.Person(r), tasks.AntragAus(r)).Stellen, a)
}

// antworten hält die Antwort zu den Beteiligungen fest; sie steht danach im Verlauf. Dieselbe
// Antwort noch einmal, etwa nach einem doppelten Klick, gilt als gespeichert.
func (h *Handler) antworten(w http.ResponseWriter, r *http.Request, beteiligungen []domain.TaskApproval, a antwort) {
	for _, b := range beteiligungen {
		if !b.MussZustimmen() {
			continue
		}
		err := h.store.AntwortZurBeteiligung(r.Context(), b.ID, a.status(), a.Text, auth.Adresse(r))
		switch {
		case errors.Is(err, domain.ErrUnveraendert):
		case errors.Is(err, sql.ErrNoRows):
			common.RespondError(w, http.StatusConflict, "Antworten geht nicht mehr: Über den Antrag ist schon entschieden.")
			return
		case err != nil:
			common.Gescheitert(w, err, "Ihre Antwort konnte nicht gespeichert werden.")
			return
		default:
			h.antraege.Geaendert()
		}
	}
	common.Erledigt(w)
}
