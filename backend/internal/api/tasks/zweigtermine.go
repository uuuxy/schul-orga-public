// zweigtermine.go – Die Schultermine nach Zweig, angemeldet mit dem eigenen Schulkonto: für die
// Zweigleitung und ihre Vertretung („Mein Zweig“) die ihrer Zweige, für die Schulleitung
// („Termine nach Zweig“) alle.
package tasks

import (
	"log/slog"
	"net/http"
	"slices"
	"time"

	"schul-orga/backend/internal/api/auth"
	"schul-orga/backend/internal/api/common"
	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/util"
)

type zweig struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type zweigtermineAntwort struct {
	Zweige  []zweig              `json:"zweige"`
	Termine []domain.Schultermin `json:"termine"`
}

// GetZweigtermine: GET /zweigtermine?von=2026-12-31&bis=…, bis ist freiwillig. Wer keinen Zweig
// leitet, bekommt leere Listen.
func (h *Handler) GetZweigtermine(w http.ResponseWriter, r *http.Request) {
	person := auth.Person(r)
	if person.Adresse == "" {
		common.RespondError(w, http.StatusUnauthorized, "Nicht angemeldet")
		return
	}
	von, bis, ok := zeitraum(w, r)
	if !ok {
		return
	}
	antwort, err := h.zweigtermine(r, person, von, bis)
	if err != nil {
		slog.Error("Schultermine konnten nicht geladen werden", "error", err)
		common.RespondError(w, http.StatusInternalServerError, "Die Termine konnten nicht geladen werden.")
		return
	}
	util.SetNoCacheHeaders(w)
	common.RespondJSON(w, http.StatusOK, antwort)
}

func (h *Handler) zweigtermine(r *http.Request, person domain.Person, von, bis string) (zweigtermineAntwort, error) {
	antwort := zweigtermineAntwort{Zweige: []zweig{}, Termine: []domain.Schultermin{}}
	abteilungen, err := h.store.GetDepartments(r.Context())
	if err != nil {
		return antwort, err
	}
	zweige, alle := domain.ZweigeDer(person, abteilungen)
	if len(zweige) == 0 {
		return antwort, nil
	}
	for _, z := range zweige {
		antwort.Zweige = append(antwort.Zweige, zweig{ID: z.ID, Name: z.Name})
	}
	termine, err := h.store.Schultermine(r.Context(), von, bis)
	if err != nil {
		return antwort, err
	}
	if !alle {
		termine = slices.DeleteFunc(termine, func(t domain.Schultermin) bool { return !t.Betrifft(zweige) })
	}
	antwort.Termine = termine
	return antwort, nil
}

// GetTermine: GET /termine?von=2026-12-31&bis=…, für den Kalender der Schulleitung.
func (h *Handler) GetTermine(w http.ResponseWriter, r *http.Request) {
	von, bis, ok := zeitraum(w, r)
	if !ok {
		return
	}
	termine, err := h.store.Termine(r.Context(), von, bis)
	if err != nil {
		slog.Error("Termine konnten nicht geladen werden", "error", err)
		common.RespondError(w, http.StatusInternalServerError, "Die Termine konnten nicht geladen werden.")
		return
	}
	util.SetNoCacheHeaders(w)
	common.RespondJSON(w, http.StatusOK, termine)
}

// zeitraum liest von und bis aus der Adresse; schreibt selbst die Fehlerantwort.
func zeitraum(w http.ResponseWriter, r *http.Request) (von, bis string, ok bool) {
	von, bis = r.URL.Query().Get("von"), r.URL.Query().Get("bis")
	if !istDatum(von) || (bis != "" && !istDatum(bis)) {
		common.RespondError(w, http.StatusBadRequest, "Bitte den Zeitraum wie 2026-12-31 angeben.")
		return "", "", false
	}
	return von, bis, true
}

func istDatum(s string) bool {
	_, err := time.Parse(time.DateOnly, s)
	return err == nil
}
