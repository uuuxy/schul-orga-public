// planung_weiterfuehren.go – Assistent, „Weiterführen“: die eigenen Klassen des Vorjahres in ihrer
// Folgeklasse als Vorschlag.
package api

import (
	"context"
	"net/http"
	"strings"

	"schul-orga/backend/internal/api/common"
	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/util"
)

// weiterfuehren: eine Klasse aus dem Vorjahr und die Klasse, die daraus geworden ist.
type weiterfuehren struct {
	FachID    string `json:"fach_id"`
	Fach      string `json:"fach"`
	KlasseAlt string `json:"klasse_alt"`
	KlasseID  int    `json:"klasse_id"`
	Klasse    string `json:"klasse"`
}

// HandleGetWeiterfuehren: GET /planung/meine/weiterfuehren?year= – leer, solange die Planung des
// Vorjahres nicht veröffentlicht ist.
func (h *Handler) HandleGetWeiterfuehren(w http.ResponseWriter, r *http.Request) {
	l, ok := h.lehrkraft(w, r)
	if !ok {
		return
	}
	vorschlaege, err := h.weiterfuehrenFuer(r.Context(), l.ID, schuljahrAus(r))
	if err != nil {
		common.Gescheitert(w, err, "Ihre Klassen aus dem Vorjahr konnten nicht geladen werden.")
		return
	}
	common.RespondJSON(w, http.StatusOK, vorschlaege)
}

func (h *Handler) weiterfuehrenFuer(ctx context.Context, lehrkraft int, jahr string) ([]weiterfuehren, error) {
	vorjahr := util.Vorjahr(jahr)
	am, err := h.store.VeroeffentlichtAm(ctx, vorjahr)
	if err != nil || am == nil {
		return []weiterfuehren{}, err
	}
	zuteilungen, err := h.store.GetZuteilungen(ctx, vorjahr)
	if err != nil {
		return nil, err
	}
	alte, err := h.store.GetKlassen(ctx, vorjahr)
	if err != nil {
		return nil, err
	}
	matrix, err := h.store.GetMatrixData(ctx, jahr)
	if err != nil {
		return nil, err
	}
	return folgeklassen(zuteilungen, lehrkraft, alte, matrix), nil
}

// folgeklassen: die eigenen Zuteilungen in den Klassen, die im neuen Jahr aus ihnen geworden sind.
// Wo eine Klasse ausläuft (Ende der Stufe) oder die Folgeklasse fehlt, entfällt der Vorschlag.
func folgeklassen(zuteilungen []domain.Zuteilung, userID int, alte []domain.Class, m *domain.MatrixData) []weiterfuehren {
	klasseNachID := make(map[int]domain.Class, len(alte))
	for _, c := range alte {
		klasseNachID[c.ID] = c
	}
	klasseNachName := make(map[string]domain.Class, len(m.Classes))
	for _, c := range m.Classes {
		klasseNachName[strings.ToUpper(c.Name)] = c
	}
	fachName := make(map[string]string, len(m.Subjects))
	for _, s := range m.Subjects {
		fachName[s.ID] = s.Name
	}
	vorschlaege := []weiterfuehren{}
	for _, z := range zuteilungen {
		alt, ok := klasseNachID[z.ClassID]
		neu, gibtEs := klasseNachName[strings.ToUpper(domain.NextClassName(alt.Name))]
		if z.UserID != userID || !ok || !gibtEs {
			continue
		}
		vorschlaege = append(vorschlaege, weiterfuehren{FachID: z.SubjectID, Fach: fachName[z.SubjectID], KlasseAlt: alt.Name, KlasseID: neu.ID, Klasse: neu.Name})
	}
	return vorschlaege
}
