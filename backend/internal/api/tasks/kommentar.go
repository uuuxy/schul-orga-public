// kommentar.go – Was zu einem Antrag geschrieben wird: Kommentare stehen im Verlauf, alle
// Beteiligten lesen und schreiben sie. Interne Notizen bleiben bei der Schulleitung.
package tasks

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"unicode/utf8"

	"schul-orga/backend/internal/api/auth"
	"schul-orga/backend/internal/api/common"
	"schul-orga/backend/internal/domain"
)

// kommentarHoechstlaenge begrenzt einen Kommentar, in Zeichen.
const kommentarHoechstlaenge = 2000

// KommentarSchreiben: POST /tasks/{id}/kommentare.
func (h *Handler) KommentarSchreiben(w http.ResponseWriter, r *http.Request) {
	eingabe, ok := common.Lies[struct {
		Text string `json:"text"`
	}](w, r)
	if ok {
		antrag := AntragAus(r)
		h.Kommentieren(w, r, antrag.ID, alsStelle(auth.Person(r), antrag), eingabe.Text, auth.Adresse(r))
	}
}

// Kommentieren hängt den Kommentar an den Verlauf und antwortet; stelle: für welche Stelle jemand
// schreibt, wer: mit welcher Adresse.
func (h *Handler) Kommentieren(w http.ResponseWriter, r *http.Request, antrag int, stelle, text, wer string) {
	text = strings.TrimSpace(text)
	if text == "" {
		common.RespondError(w, http.StatusBadRequest, "Der Kommentar ist leer.")
		return
	}
	if utf8.RuneCountInString(text) > kommentarHoechstlaenge {
		common.RespondError(w, http.StatusBadRequest, fmt.Sprintf("Ein Kommentar hat höchstens %d Zeichen.", kommentarHoechstlaenge))
		return
	}
	if err := h.store.KommentarSchreiben(r.Context(), antrag, stelle, text, wer); err != nil {
		common.Gescheitert(w, err, "Der Kommentar konnte nicht gespeichert werden.")
		return
	}
	h.Geaendert()
	common.Erledigt(w)
}

// alsStelle: Für welche Stelle jemand schreibt; leer, wenn als Lehrkraft oder Schulleitung.
func alsStelle(p domain.Person, antrag *domain.Task) string {
	b := domain.BeteiligtAm(p, antrag)
	if b.Lehrkraft || b.Schulleitung || len(b.Stellen) == 0 {
		return ""
	}
	return b.Stellen[0].Role
}

// NotizenSpeichern: PATCH /tasks/{id}/notes. Vorher ist der Text, der beim Schreiben dastand: Hat
// inzwischen jemand anderes etwas notiert, geht es nicht verloren.
func (h *Handler) NotizenSpeichern(w http.ResponseWriter, r *http.Request) {
	eingabe, ok := common.Lies[struct {
		Vorher string `json:"vorher"`
		Notes  string `json:"notes"`
	}](w, r)
	if !ok {
		return
	}
	err := h.store.UpdateTaskNotes(r.Context(), AntragAus(r).ID, eingabe.Vorher, eingabe.Notes)
	if errors.Is(err, domain.ErrInzwischenAnders) {
		common.RespondError(w, http.StatusConflict, "Jemand anderes hat inzwischen etwas notiert. Bitte laden Sie die Seite neu.")
		return
	}
	if err != nil {
		common.Gescheitert(w, err, "Die Notizen konnten nicht gespeichert werden.")
		return
	}
	h.Geaendert()
	common.Erledigt(w)
}
