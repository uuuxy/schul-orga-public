// planung_vorschlag.go – Der automatische Vorschlag im Cockpit: ansehen und übernehmen.
package api

import (
	"context"
	"net/http"

	"schul-orga/backend/internal/api/common"
	"schul-orga/backend/internal/api/live"
	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/stunden"
)

// HandleGetVorschlag: GET /planung/vorschlag?year= – was er zuteilen und was er offen lassen würde.
func (h *Handler) HandleGetVorschlag(w http.ResponseWriter, r *http.Request) {
	v, err := h.vorschlag(r.Context(), schuljahrAus(r))
	if err != nil {
		common.Gescheitert(w, err, "Der Vorschlag konnte nicht berechnet werden.")
		return
	}
	common.RespondJSON(w, http.StatusOK, v)
}

// HandleVorschlagUebernehmen: POST /planung/vorschlag – ersetzt die Zuteilungen aus dem letzten
// Vorschlag. Antwortet mit dem, was jetzt gilt: Seit dem Ansehen kann ein Wunsch dazugekommen sein.
func (h *Handler) HandleVorschlagUebernehmen(w http.ResponseWriter, r *http.Request) {
	a, ok := common.Lies[zuteilungAnfrage](w, r)
	if !ok || !pruefeSchuljahr(w, a.SchoolYear) {
		return
	}
	v, err := h.vorschlag(r.Context(), a.SchoolYear)
	if err == nil {
		err = h.store.VorschlagUebernehmen(r.Context(), a.SchoolYear, v.Zuteilungen)
	}
	if err != nil {
		common.Gescheitert(w, err, "Der Vorschlag konnte nicht übernommen werden.")
		return
	}
	h.live.AnAdministration(live.Ereignis{Art: live.Zuteilungen})
	common.RespondJSON(w, http.StatusOK, v)
}

func (h *Handler) vorschlag(ctx context.Context, jahr string) (domain.Vorschlag, error) {
	matrix, err := h.store.GetMatrixData(ctx, jahr)
	if err != nil {
		return domain.Vorschlag{}, err
	}
	wuensche, err := h.store.GetWishes(ctx, jahr)
	if err != nil {
		return domain.Vorschlag{}, err
	}
	zuteilungen, err := h.store.GetZuteilungen(ctx, jahr)
	if err != nil {
		return domain.Vorschlag{}, err
	}
	kollegium, err := h.store.GetPlanungslehrkraefte(ctx, jahr)
	if err != nil {
		return domain.Vorschlag{}, err
	}
	return stunden.Vorschlagen(matrix, wuensche, zuteilungen, kollegium), nil
}
