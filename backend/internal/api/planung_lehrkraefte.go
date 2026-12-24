// planung_lehrkraefte.go – Das Kollegium im Cockpit: je Lehrkraft ihre Fächer, ihr Soll und was sie
// außer ihren Wünschen angegeben hat. Ihre zugeteilten Stunden zählt die Oberfläche aus den Zuteilungen.
package api

import (
	"net/http"

	"schul-orga/backend/internal/api/common"
	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/stunden"
)

type planungslehrkraftAntwort struct {
	domain.Planungslehrkraft
	// Soll fehlt (null), solange die Lehrkraft kein Deputat angegeben hat.
	Soll *float64 `json:"soll"`
}

// HandleGetPlanungslehrkraefte: GET /planung/lehrkraefte?year=
func (h *Handler) HandleGetPlanungslehrkraefte(w http.ResponseWriter, r *http.Request) {
	lehrkraefte, err := h.store.GetPlanungslehrkraefte(r.Context(), schuljahrAus(r))
	if err != nil {
		common.Gescheitert(w, err, "Die Lehrkräfte konnten nicht geladen werden.")
		return
	}
	antwort := make([]planungslehrkraftAntwort, len(lehrkraefte))
	for i, l := range lehrkraefte {
		antwort[i] = planungslehrkraftAntwort{Planungslehrkraft: l, Soll: stunden.Soll(l.LehrkraftStunden)}
	}
	common.RespondJSON(w, http.StatusOK, antwort)
}
