// settings_roles.go – Einstellungen → Rollen & Rechte: wer mehr darf als eine Lehrkraft.
package api

import (
	"net/http"
	"slices"
	"strings"

	"schul-orga/backend/internal/api/auth"
	"schul-orga/backend/internal/api/common"
	"schul-orga/backend/internal/domain"
)

type rolleAnfrage struct {
	Email string `json:"email"`
	Role  string `json:"role"`
}

// HandleGetRoles: GET /admin/roles – je Adresse die Rolle.
func (h *Handler) HandleGetRoles(w http.ResponseWriter, r *http.Request) {
	rollen, err := h.store.GetAllRoles(r.Context())
	if err != nil {
		common.Gescheitert(w, err, "Die Rollen konnten nicht geladen werden.")
		return
	}
	common.RespondJSON(w, http.StatusOK, rollen)
}

// HandleUpdateRole: POST /admin/roles. Die eigene Administration nimmt sich niemand selbst: So bleibt
// immer jemand übrig, der Rollen vergeben kann.
func (h *Handler) HandleUpdateRole(w http.ResponseWriter, r *http.Request) {
	a, ok := common.Lies[rolleAnfrage](w, r)
	if !ok {
		return
	}
	a.Email, a.Role = strings.ToLower(strings.TrimSpace(a.Email)), strings.ToLower(strings.TrimSpace(a.Role))
	if !slices.Contains([]string{domain.RoleAdmin, domain.RoleStaff, domain.RoleTeacher}, a.Role) || !domain.IstAdresse(a.Email) {
		common.RespondError(w, http.StatusBadRequest, "Gebraucht werden eine E-Mail-Adresse und eine der Rollen.")
		return
	}
	if strings.EqualFold(a.Email, auth.Adresse(r)) && a.Role != domain.RoleAdmin {
		common.RespondError(w, http.StatusForbidden, "Die eigene Administration können Sie nicht abgeben. Das macht eine andere Administratorin oder ein anderer Administrator.")
		return
	}
	if err := h.store.UpdateUserRole(r.Context(), a.Email, a.Role); err != nil {
		common.Gescheitert(w, err, "Die Rolle konnte nicht gespeichert werden.")
		return
	}
	common.Erledigt(w)
}
