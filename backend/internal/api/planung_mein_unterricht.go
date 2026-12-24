// mein_unterricht.go – „Mein Unterricht“: die eigenen Zuteilungen des jüngsten veröffentlichten
// Schuljahres. Vor der Veröffentlichung sind sie ein Arbeitsstand der Schulleitung.
package api

import (
	"context"
	"net/http"

	"schul-orga/backend/internal/api/common"
	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/stunden"
)

type unterricht struct {
	Klasse  string `json:"klasse"`
	Fach    string `json:"fach"`
	Stunden int    `json:"stunden"`
}

type meinUnterricht struct {
	// SchoolYear ist leer, solange keine Planung veröffentlicht ist.
	SchoolYear string       `json:"school_year"`
	Unterricht []unterricht `json:"unterricht"`
	Summe      int          `json:"summe"`
	Soll       *float64     `json:"soll"`
}

// HandleGetMeinUnterricht: GET /planung/meine/unterricht
func (h *Handler) HandleGetMeinUnterricht(w http.ResponseWriter, r *http.Request) {
	l, ok := h.lehrkraft(w, r)
	if !ok {
		return
	}
	antwort, err := h.ladeMeinUnterricht(r.Context(), l.ID)
	if err != nil {
		common.Gescheitert(w, err, "Ihr Unterricht konnte nicht geladen werden.")
		return
	}
	common.RespondJSON(w, http.StatusOK, antwort)
}

func (h *Handler) ladeMeinUnterricht(ctx context.Context, lehrkraft int) (meinUnterricht, error) {
	mein := meinUnterricht{Unterricht: []unterricht{}}
	jahr, err := h.store.GetVeroeffentlichtesJahr(ctx)
	if err != nil || jahr == "" {
		return mein, err
	}
	mein.SchoolYear = jahr
	matrix, err := h.store.GetMatrixData(ctx, jahr)
	if err != nil {
		return mein, err
	}
	zuteilungen, err := h.store.GetZuteilungen(ctx, jahr)
	if err != nil {
		return mein, err
	}
	angaben, err := h.store.GetMeineEinsatzwuensche(ctx, lehrkraft, jahr)
	if err != nil {
		return mein, err
	}
	mein.Soll = stunden.Soll(angaben.LehrkraftStunden)
	mein.Unterricht, mein.Summe = unterrichtVon(lehrkraft, matrix, zuteilungen)
	return mein, nil
}

// unterrichtVon liefert die Zuteilungen einer Person in der Reihenfolge der Klassen.
func unterrichtVon(userID int, matrix *domain.MatrixData, zuteilungen []domain.Zuteilung) ([]unterricht, int) {
	fachName := make(map[string]string, len(matrix.Subjects))
	for _, s := range matrix.Subjects {
		fachName[s.ID] = s.Name
	}
	tafel := stunden.NeueTafel(matrix)
	liste, summe := []unterricht{}, 0
	for _, k := range matrix.Classes {
		for _, z := range zuteilungen {
			if z.UserID != userID || z.ClassID != k.ID {
				continue
			}
			std := tafel.Stunden(k.ID, z.SubjectID)
			liste = append(liste, unterricht{Klasse: k.Name, Fach: fachName[z.SubjectID], Stunden: std})
			summe += std
		}
	}
	return liste, summe
}
