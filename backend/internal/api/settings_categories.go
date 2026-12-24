// settings_categories.go – Einstellungen → Kategorien: die Antragsarten mit Farbe und Stellen.
package api

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"schul-orga/backend/internal/api/common"
	"schul-orga/backend/internal/domain"

	"github.com/go-chi/chi/v5"
)

// farbmuster: Die Farbe steht im style-Attribut, dort hat nur #RRGGBB etwas zu suchen.
var farbmuster = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)

const hoechstensKategoriename = 60

// GetCategories: GET /categories – auch ohne Anmeldung, die Seiten hinter den Links brauchen sie.
func (h *Handler) GetCategories(w http.ResponseWriter, r *http.Request) {
	kategorien, err := h.store.GetCategories(r.Context())
	if err != nil {
		common.Gescheitert(w, err, "Die Kategorien konnten nicht geladen werden.")
		return
	}
	common.RespondJSON(w, http.StatusOK, kategorien)
}

// HandleCreateCategory: POST /admin/categories
func (h *Handler) HandleCreateCategory(w http.ResponseWriter, r *http.Request) {
	if k, ok := leseKategorie(w, r); ok {
		antworteKategorie(w, h.store.CreateCategory(r.Context(), k), k.Name)
	}
}

// HandleUpdateCategory: PUT /admin/categories/{id} – ein neuer Name gilt auch für die gestellten Anträge.
func (h *Handler) HandleUpdateCategory(w http.ResponseWriter, r *http.Request) {
	k, ok := leseKategorie(w, r)
	if !ok {
		return
	}
	k.ID = kategorieID(r)
	antworteKategorie(w, h.store.UpdateCategory(r.Context(), k), k.Name)
}

// HandleDeleteCategory: DELETE /admin/categories/{id} – gestellte Anträge behalten ihren Namen.
func (h *Handler) HandleDeleteCategory(w http.ResponseWriter, r *http.Request) {
	antworteKategorie(w, h.store.DeleteCategory(r.Context(), kategorieID(r)), "")
}

// kategorieID aus dem Pfad; 0 gibt es nicht, der Store meldet sie als unbekannt.
func kategorieID(r *http.Request) int {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	return id
}

func leseKategorie(w http.ResponseWriter, r *http.Request) (domain.Category, bool) {
	k, ok := common.Lies[domain.Category](w, r)
	if !ok {
		return k, false
	}
	k.Name = strings.TrimSpace(k.Name)
	if k.Name == "" || utf8.RuneCountInString(k.Name) > hoechstensKategoriename {
		common.RespondError(w, http.StatusBadRequest, "Eine Kategorie braucht einen Namen mit höchstens 60 Zeichen.")
		return k, false
	}
	if !farbmuster.MatchString(k.Color) {
		common.RespondError(w, http.StatusBadRequest, "Die Farbe muss die Form #4285F4 haben.")
		return k, false
	}
	return k, true
}

func antworteKategorie(w http.ResponseWriter, err error, name string) {
	switch {
	case errors.Is(err, sql.ErrNoRows):
		common.RespondError(w, http.StatusNotFound, "Diese Kategorie gibt es nicht mehr.")
	case errors.Is(err, domain.ErrFesteKategorie):
		common.RespondError(w, http.StatusConflict, "Diese Kategorie hat ein eigenes Formular. Ihr Name bleibt, und sie lässt sich nicht löschen.")
	case err != nil:
		common.RespondSaveError(w, err, fmt.Sprintf("Eine Kategorie „%s“ gibt es schon.", name), "Die Kategorie konnte nicht gespeichert werden.")
	default:
		common.Erledigt(w)
	}
}
