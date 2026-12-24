// planung_person.go – Wer in der Planung etwas tut: die Lehrkraft hinter der Anmeldung, und ob sie
// gerade schreiben darf. Jeder Schritt antwortet bei Fehlern selbst und meldet false.
package api

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"

	"schul-orga/backend/internal/api/auth"
	"schul-orga/backend/internal/api/common"
	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/util"
)

const ohneKuerzel = "Für Ihr Konto ist noch kein Kürzel eingetragen. Die Schulleitung ergänzt es unter Einstellungen → Lehrkräfte."

// schuljahrAus liest ?year=, sonst gilt das laufende Schuljahr.
func schuljahrAus(r *http.Request) string {
	if jahr := strings.TrimSpace(r.URL.Query().Get("year")); jahr != "" {
		return jahr
	}
	return util.CurrentSchoolYear()
}

// lehrkraft liefert die angemeldete Lehrkraft. Wer nicht zum Kollegium gehört, bekommt 403.
func (h *Handler) lehrkraft(w http.ResponseWriter, r *http.Request) (domain.Lehrkraft, bool) {
	l, err := h.store.GetLehrkraft(r.Context(), auth.Adresse(r))
	if errors.Is(err, sql.ErrNoRows) {
		common.RespondError(w, http.StatusForbidden, ohneKuerzel)
		return l, false
	}
	if err != nil {
		common.Gescheitert(w, err, "Ihr Eintrag im Kollegium konnte nicht geladen werden.")
		return l, false
	}
	return l, true
}

// schreibendeLehrkraft: Eigene Einsatzwünsche ändert, wer zum Kollegium gehört, und nur, solange die
// Abfrage für das Schuljahr läuft. Veröffentlichen beendet sie.
func (h *Handler) schreibendeLehrkraft(w http.ResponseWriter, r *http.Request, jahr string) (domain.Lehrkraft, bool) {
	if !pruefeSchuljahr(w, jahr) {
		return domain.Lehrkraft{}, false
	}
	l, ok := h.lehrkraft(w, r)
	if !ok {
		return l, false
	}
	abfrage, err := h.store.GetAbfrage(r.Context(), jahr)
	if err != nil {
		common.Gescheitert(w, err, "Der Stand der Abfrage konnte nicht geprüft werden.")
		return l, false
	}
	if !abfrage.Laeuft {
		common.RespondError(w, http.StatusForbidden, "Die Abfrage der Einsatzwünsche ist beendet.")
		return l, false
	}
	return l, true
}
