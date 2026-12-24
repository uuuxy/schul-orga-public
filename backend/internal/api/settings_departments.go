// settings_departments.go – Einstellungen → Abteilungen: Stellen und Zweige mit Person und Vertretung.
package api

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"schul-orga/backend/internal/api/auth"
	"schul-orga/backend/internal/api/common"
	"schul-orga/backend/internal/domain"

	"github.com/go-chi/chi/v5"
)

// HandleGetDepartments: GET /admin/departments
func (h *Handler) HandleGetDepartments(w http.ResponseWriter, r *http.Request) {
	abteilungen, err := h.store.GetDepartments(r.Context())
	if err != nil {
		common.Gescheitert(w, err, "Die Abteilungen konnten nicht geladen werden.")
		return
	}
	common.RespondJSON(w, http.StatusOK, abteilungen)
}

// HandleUpdateDepartment: POST /admin/departments – legt eine Abteilung an oder ändert sie. Offene
// Anfragen der Stelle gehen dabei an die neue Person.
func (h *Handler) HandleUpdateDepartment(w http.ResponseWriter, r *http.Request) {
	a, ok := common.Lies[domain.Department](w, r)
	if !ok {
		return
	}
	a.ID, a.Name = strings.TrimSpace(a.ID), strings.TrimSpace(a.Name)
	a.ManagerEmail, a.Vertretung = strings.ToLower(strings.TrimSpace(a.ManagerEmail)), strings.ToLower(strings.TrimSpace(a.Vertretung))
	if a.ID == "" || a.Name == "" {
		common.RespondError(w, http.StatusBadRequest, "Eine Abteilung braucht einen Namen.")
		return
	}
	for _, adresse := range []string{a.ManagerEmail, a.Vertretung} {
		if adresse != "" && !domain.IstAdresse(adresse) {
			common.RespondError(w, http.StatusBadRequest, fmt.Sprintf("„%s“ ist keine vollständige E-Mail-Adresse.", adresse))
			return
		}
	}
	if err := h.store.UpdateDepartment(r.Context(), a, auth.Adresse(r)); err != nil {
		common.Gescheitert(w, err, "Die Abteilung konnte nicht gespeichert werden.")
		return
	}
	h.Tasks.Geaendert()
	common.Erledigt(w)
}

// HandleDeleteDepartment: DELETE /admin/departments/{id}
func (h *Handler) HandleDeleteDepartment(w http.ResponseWriter, r *http.Request) {
	id, _ := url.PathUnescape(chi.URLParam(r, "id"))
	switch err := h.store.DeleteDepartment(r.Context(), id); {
	case errors.Is(err, sql.ErrNoRows):
		common.RespondError(w, http.StatusNotFound, "Diese Abteilung gibt es nicht mehr.")
	case err != nil:
		common.Gescheitert(w, err, "Die Abteilung konnte nicht gelöscht werden.")
	default:
		common.Erledigt(w)
	}
}
