// Package kollegium bedient Einstellungen → Lehrkräfte: wer zum Kollegium gehört, mit Adresse und
// Kürzel, einzeln oder aus einer Datei.
package kollegium

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"schul-orga/backend/internal/api/common"
	"schul-orga/backend/internal/domain"

	"github.com/go-chi/chi/v5"
)

// Store: was der Handler von der Datenbank braucht.
type Store interface {
	GetLehrkraefte(ctx context.Context) ([]domain.Lehrkraft, error)
	SaveLehrkraft(ctx context.Context, l domain.Lehrkraft) error
	DeleteLehrkraft(ctx context.Context, id int) error
	LehrkraefteAbgleichen(ctx context.Context, liste []domain.Lehrkraft) (domain.Kollegiumsabgleich, error)
}

// Handler bedient /api/admin/teachers.
type Handler struct{ store Store }

// NewHandler verbindet den Handler mit der Datenbank.
func NewHandler(store Store) *Handler { return &Handler{store: store} }

// Liste: GET /admin/teachers
func (h *Handler) Liste(w http.ResponseWriter, r *http.Request) {
	liste, err := h.store.GetLehrkraefte(r.Context())
	if err != nil {
		common.Gescheitert(w, err, "Die Lehrkräfte konnten nicht geladen werden.")
		return
	}
	common.RespondJSON(w, http.StatusOK, liste)
}

// Speichern: POST /admin/teachers – trägt eine Lehrkraft ein oder ändert sie, mit id auch ihre Adresse.
func (h *Handler) Speichern(w http.ResponseWriter, r *http.Request) {
	l, ok := common.Lies[domain.Lehrkraft](w, r)
	if !ok {
		return
	}
	l, err := l.Bereinigt()
	if err != nil {
		common.RespondError(w, http.StatusBadRequest, err.Error())
		return
	}
	switch err := h.store.SaveLehrkraft(r.Context(), l); {
	case errors.Is(err, sql.ErrNoRows):
		common.RespondError(w, http.StatusNotFound, "Diese Lehrkraft gibt es nicht mehr.")
	case errors.Is(err, domain.ErrAdresseVergeben):
		common.RespondError(w, http.StatusConflict, "Diese Adresse hat schon eine andere Lehrkraft.")
	case err != nil:
		common.RespondSaveError(w, err, fmt.Sprintf("Das Kürzel %s hat schon eine andere Lehrkraft.", l.Kuerzel),
			"Die Lehrkraft konnte nicht gespeichert werden.")
	default:
		common.Erledigt(w)
	}
}

// Entfernen: DELETE /admin/teachers/{id}
func (h *Handler) Entfernen(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err == nil {
		err = h.store.DeleteLehrkraft(r.Context(), id)
	} else {
		err = sql.ErrNoRows
	}
	switch {
	case errors.Is(err, sql.ErrNoRows):
		common.RespondError(w, http.StatusNotFound, "Diese Lehrkraft gibt es nicht mehr.")
	case err != nil:
		common.Gescheitert(w, err, "Die Lehrkraft konnte nicht entfernt werden.")
	default:
		common.Erledigt(w)
	}
}

// abgleichAntwort: die Änderungen und wie viele Zeilen der Datei keine Lehrkraft nennen.
type abgleichAntwort struct {
	domain.Kollegiumsabgleich
	Ausgelassen int `json:"ausgelassen"`
}

// Vorschau: POST /admin/teachers/import/vorschau – was die Datei ändern würde.
func (h *Handler) Vorschau(w http.ResponseWriter, r *http.Request) {
	liste, ausgelassen, ok := leseDatei(w, r)
	if !ok {
		return
	}
	heute, err := h.store.GetLehrkraefte(r.Context())
	if err != nil {
		common.Gescheitert(w, err, "Die Lehrkräfte konnten nicht geladen werden.")
		return
	}
	common.RespondJSON(w, http.StatusOK, abgleichAntwort{domain.VergleicheKollegium(heute, liste), ausgelassen})
}

// Importieren: POST /admin/teachers/import – macht die Datei zum Kollegium.
func (h *Handler) Importieren(w http.ResponseWriter, r *http.Request) {
	liste, ausgelassen, ok := leseDatei(w, r)
	if !ok {
		return
	}
	abgleich, err := h.store.LehrkraefteAbgleichen(r.Context(), liste)
	if err != nil {
		common.Gescheitert(w, err, "Die Lehrkräfte konnten nicht übernommen werden. Es hat sich nichts geändert.")
		return
	}
	common.RespondJSON(w, http.StatusOK, abgleichAntwort{abgleich, ausgelassen})
}
