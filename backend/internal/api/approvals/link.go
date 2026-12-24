// link.go – Der Link aus der Mail an eine Stelle: Sie liest den Antrag, holt die Anhänge,
// kommentiert und antwortet, ohne Anmeldung. Wie lange er gilt, prüft store.GetApprovalByToken; ein abgelaufener
// Link antwortet wie einer, den es nicht gibt.
package approvals

import (
	"fmt"
	"net/http"

	"schul-orga/backend/internal/api/common"
	"schul-orga/backend/internal/api/tasks"
	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/util"

	"github.com/go-chi/chi/v5"
)

// AntragZumLink: GET /tasks/approve/{token}, mit der eigenen Beteiligung.
func (h *Handler) AntragZumLink(w http.ResponseWriter, r *http.Request) {
	token := chi.URLParam(r, "token")
	b, antrag, ok := h.zumLink(w, r, token)
	if !ok {
		return
	}
	dto := antrag.ToBeteiligtenDTO(domain.RechteZumLink(*b, antrag))
	for i := range dto.Attachments { // ohne Anmeldung holt die Stelle sie über denselben Link
		dto.Attachments[i].URL = fmt.Sprintf("/api/tasks/approve/%s/anhaenge/%d", token, dto.Attachments[i].ID)
	}
	dto.Beteiligung = b.ToBeteiligungDTO()
	util.SetNoCacheHeaders(w)
	common.RespondJSON(w, http.StatusOK, dto)
}

// AnhangZumLink: GET /tasks/approve/{token}/anhaenge/{anhang}.
func (h *Handler) AnhangZumLink(w http.ResponseWriter, r *http.Request) {
	if _, antrag, ok := h.zumLink(w, r, chi.URLParam(r, "token")); ok {
		h.anhaenge.Ausliefern(w, r, antrag.Attachments)
	}
}

// AntwortZumLink: POST /tasks/approve. Der Schlüssel steht im Inhalt statt in der Adresse, damit er
// nicht ins Protokoll der Anfragen kommt. Ob die Stelle antworten darf, sagt domain.RechteZumLink.
func (h *Handler) AntwortZumLink(w http.ResponseWriter, r *http.Request) {
	eingabe, ok := common.Lies[struct {
		Token string `json:"token"`
		antwort
	}](w, r)
	if !ok || !eingabe.pruefen(w) {
		return
	}
	b, antrag, ok := h.zumLink(w, r, eingabe.Token)
	if !ok || !tasks.RechtPruefen(w, domain.RechteZumLink(*b, antrag), antrag.Status, domain.RechtAntworten) {
		return
	}
	h.antworten(w, r, []domain.TaskApproval{*b}, eingabe.antwort)
}

// KommentarZumLink: POST /tasks/approve/kommentar.
func (h *Handler) KommentarZumLink(w http.ResponseWriter, r *http.Request) {
	eingabe, ok := common.Lies[struct {
		Token string `json:"token"`
		Text  string `json:"text"`
	}](w, r)
	if !ok {
		return
	}
	b, antrag, ok := h.zumLink(w, r, eingabe.Token)
	if ok && tasks.RechtPruefen(w, domain.RechteZumLink(*b, antrag), antrag.Status, domain.RechtKommentieren) {
		h.antraege.Kommentieren(w, r, antrag.ID, b.Role, eingabe.Text, b.Email)
	}
}

// zumLink lädt die Beteiligung zu einem Link und ihren Antrag und schreibt selbst die Fehlerantwort.
func (h *Handler) zumLink(w http.ResponseWriter, r *http.Request, token string) (*domain.TaskApproval, *domain.Task, bool) {
	b, err := h.store.GetApprovalByToken(r.Context(), token)
	if err == nil {
		var antrag *domain.Task
		if antrag, err = h.store.GetTaskByID(r.Context(), b.TaskID); err == nil {
			return b, antrag, true
		}
	}
	common.RespondError(w, http.StatusNotFound, "Dieser Link ist ungültig oder abgelaufen.")
	return nil, nil, false
}
