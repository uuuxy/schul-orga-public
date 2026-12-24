// planung_meine.go – Der Assistent „Meine Einsatzwünsche“: Fächer, Stunden, Sonstiges und Abgabe der
// angemeldeten Lehrkraft. Ihre Wünsche in der Matrix stehen in planung_matrix.go.
//
// Jede Angabe wird für sich gespeichert, „Absenden“ hält nur den Zeitpunkt fest. Das Soll rechnet das
// Paket stunden.
package api

import (
	"net/http"
	"slices"
	"strings"
	"unicode/utf8"

	"schul-orga/backend/internal/api/common"
	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/stunden"
)

const (
	hoechstensStunden = 40
	hoechstensZeichen = 2000
	hoechstensFaecher = 50
)

type einsatzwuenscheAntwort struct {
	domain.Einsatzwuensche
	Soll *float64 `json:"soll"`
}

// HandleGetMeineEinsatzwuensche: GET /planung/meine/einsatzwuensche?year=
func (h *Handler) HandleGetMeineEinsatzwuensche(w http.ResponseWriter, r *http.Request) {
	l, ok := h.lehrkraft(w, r)
	if !ok {
		return
	}
	e, err := h.store.GetMeineEinsatzwuensche(r.Context(), l.ID, schuljahrAus(r))
	if err != nil {
		common.Gescheitert(w, err, "Ihre Einsatzwünsche konnten nicht geladen werden.")
		return
	}
	common.RespondJSON(w, http.StatusOK, einsatzwuenscheAntwort{Einsatzwuensche: e, Soll: stunden.Soll(e.LehrkraftStunden)})
}

// HandleGetMeineFaecher: GET /planung/meine/faecher
func (h *Handler) HandleGetMeineFaecher(w http.ResponseWriter, r *http.Request) {
	l, ok := h.lehrkraft(w, r)
	if !ok {
		return
	}
	faecher, err := h.store.GetMeineFaecher(r.Context(), l.ID)
	if err != nil {
		common.Gescheitert(w, err, "Ihre Fächer konnten nicht geladen werden.")
		return
	}
	common.RespondJSON(w, http.StatusOK, faecher)
}

type faecherAnfrage struct {
	SchoolYear string   `json:"school_year"`
	Faecher    []string `json:"faecher"`
}

// HandlePutMeineFaecher: PUT /planung/meine/faecher
func (h *Handler) HandlePutMeineFaecher(w http.ResponseWriter, r *http.Request) {
	a, ok := common.Lies[faecherAnfrage](w, r)
	if !ok {
		return
	}
	if len(a.Faecher) > hoechstensFaecher {
		common.RespondError(w, http.StatusBadRequest, "Höchstens 50 Fächer.")
		return
	}
	l, ok := h.schreibendeLehrkraft(w, r, a.SchoolYear)
	if !ok {
		return
	}
	if err := h.store.SetzeMeineFaecher(r.Context(), l.ID, a.Faecher); err != nil {
		common.Gescheitert(w, err, "Ihre Fächer konnten nicht gespeichert werden.")
		return
	}
	common.Erledigt(w)
}

type stundenAnfrage struct {
	SchoolYear string `json:"school_year"`
	domain.LehrkraftStunden
}

// HandlePutMeineStunden: PUT /planung/meine/stunden. Antwortet mit dem neuen Soll.
func (h *Handler) HandlePutMeineStunden(w http.ResponseWriter, r *http.Request) {
	a, ok := common.Lies[stundenAnfrage](w, r)
	if !ok || !pruefeStunden(w, a.LehrkraftStunden) {
		return
	}
	l, ok := h.schreibendeLehrkraft(w, r, a.SchoolYear)
	if !ok {
		return
	}
	a.Grund = strings.TrimSpace(a.Grund)
	if err := h.store.SaveMeineStunden(r.Context(), l.ID, a.SchoolYear, a.LehrkraftStunden); err != nil {
		common.Gescheitert(w, err, "Ihre Stunden konnten nicht gespeichert werden.")
		return
	}
	common.RespondJSON(w, http.StatusOK, map[string]*float64{"soll": stunden.Soll(a.LehrkraftStunden)})
}

// pruefeStunden: Deputat 0 bis 40, die Reduzierung nicht darüber.
func pruefeStunden(w http.ResponseWriter, s domain.LehrkraftStunden) bool {
	fehler := ""
	switch {
	case s.Deputat != nil && (*s.Deputat < 0 || *s.Deputat > hoechstensStunden):
		fehler = "Das Deputat liegt zwischen 0 und 40 Stunden."
	case s.Reduzierung < 0 || s.Reduzierung > hoechstensStunden || (s.Deputat != nil && s.Reduzierung > *s.Deputat):
		fehler = "Die Reduzierung liegt zwischen 0 und dem Deputat."
	case utf8.RuneCountInString(s.Grund) > hoechstensZeichen:
		fehler = "Höchstens 2000 Zeichen je Feld."
	}
	if fehler != "" {
		common.RespondError(w, http.StatusBadRequest, fehler)
	}
	return fehler == ""
}

type sonstigesAnfrage struct {
	SchoolYear string `json:"school_year"`
	domain.Sonstiges
}

// HandlePutMeinSonstiges: PUT /planung/meine/sonstiges
func (h *Handler) HandlePutMeinSonstiges(w http.ResponseWriter, r *http.Request) {
	a, ok := common.Lies[sonstigesAnfrage](w, r)
	if !ok || !pruefeSonstiges(w, a.Sonstiges) {
		return
	}
	l, ok := h.schreibendeLehrkraft(w, r, a.SchoolYear)
	if !ok {
		return
	}
	if err := h.store.SaveMeinSonstiges(r.Context(), l.ID, a.SchoolYear, a.Sonstiges); err != nil {
		common.Gescheitert(w, err, "Ihre Angaben konnten nicht gespeichert werden.")
		return
	}
	common.Erledigt(w)
}

func pruefeSonstiges(w http.ResponseWriter, so domain.Sonstiges) bool {
	if !slices.Contains([]string{"", "Fortsetzung", "Neu", "Keine"}, so.Klassenleitung) {
		common.RespondError(w, http.StatusBadRequest, "Klassenleitung: Fortsetzung, Neu oder Keine.")
		return false
	}
	for _, text := range []string{so.AGs, so.Aufsichten, so.Stundenplan, so.Hinweis} {
		if utf8.RuneCountInString(text) > hoechstensZeichen {
			common.RespondError(w, http.StatusBadRequest, "Höchstens 2000 Zeichen je Feld.")
			return false
		}
	}
	return true
}

// HandleAbgeben: POST /planung/meine/abgabe – die Lehrkraft ist fertig.
func (h *Handler) HandleAbgeben(w http.ResponseWriter, r *http.Request) {
	a, ok := common.Lies[struct {
		SchoolYear string `json:"school_year"`
	}](w, r)
	if !ok {
		return
	}
	l, ok := h.schreibendeLehrkraft(w, r, a.SchoolYear)
	if !ok {
		return
	}
	am, err := h.store.MarkiereAbgegeben(r.Context(), l.ID, a.SchoolYear)
	if err != nil {
		common.Gescheitert(w, err, "Ihre Einsatzwünsche konnten nicht abgegeben werden.")
		return
	}
	common.RespondJSON(w, http.StatusOK, map[string]any{"abgegeben_am": am})
}
