// planung_ablauf.go – Planungsseite: der Stand aller vier Schritte eines Schuljahres
// (vorbereiten, Wünsche sammeln, verteilen, abschließen), dazu Veröffentlichen und Zurücknehmen.
package api

import (
	"context"
	"errors"
	"net/http"
	"time"

	"schul-orga/backend/internal/api/common"
	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/mail"
	"schul-orga/backend/internal/stunden"
	"schul-orga/backend/internal/util"
)

type ablaufAntwort struct {
	SchoolYear        string                     `json:"school_year"`
	Klassen           int                        `json:"klassen"`
	Kurse             int                        `json:"kurse"`
	Lehrkraefte       []domain.Planungslehrkraft `json:"lehrkraefte"`
	Abfrage           domain.Abfrage             `json:"abfrage"`
	StundenBedarf     int                        `json:"stunden_bedarf"`
	StundenVerteilt   int                        `json:"stunden_verteilt"`
	Zuteilungen       int                        `json:"zuteilungen"`
	VeroeffentlichtAm *time.Time                 `json:"veroeffentlicht_am"`
	Folgejahr         string                     `json:"folgejahr"`
	FolgejahrKlassen  int                        `json:"folgejahr_klassen"`
}

// phasenstand: was jede Person über die Planung wissen darf, ohne Personenbezug.
type phasenstand struct {
	domain.Abfrage
	// Veroeffentlicht: das jüngste Schuljahr mit veröffentlichter Planung, sonst leer.
	Veroeffentlicht string `json:"veroeffentlicht"`
}

// HandleGetAblauf: GET /planung/ablauf?year=
func (h *Handler) HandleGetAblauf(w http.ResponseWriter, r *http.Request) {
	antwort, err := h.ladeAblauf(r.Context(), schuljahrAus(r))
	if err != nil {
		common.Gescheitert(w, err, "Der Stand der Planung konnte nicht geladen werden.")
		return
	}
	common.RespondJSON(w, http.StatusOK, antwort)
}

func (h *Handler) ladeAblauf(ctx context.Context, jahr string) (ablaufAntwort, error) {
	a := ablaufAntwort{SchoolYear: jahr, Folgejahr: util.Folgejahr(jahr)}
	matrix, err := h.store.GetMatrixData(ctx, jahr)
	if err != nil {
		return a, err
	}
	zuteilungen, err := h.store.GetZuteilungen(ctx, jahr)
	if err != nil {
		return a, err
	}
	a.Klassen, a.Kurse, a.Zuteilungen = len(domain.OhneOberstufe(matrix.Classes)), len(matrix.Kurse), len(zuteilungen)
	a.StundenBedarf, a.StundenVerteilt = stunden.NeueTafel(matrix).Bilanz(zuteilungen)
	if a.Lehrkraefte, err = h.store.GetPlanungslehrkraefte(ctx, jahr); err != nil {
		return a, err
	}
	if a.Abfrage, err = h.store.GetAbfrage(ctx, jahr); err != nil {
		return a, err
	}
	if a.VeroeffentlichtAm, err = h.store.VeroeffentlichtAm(ctx, jahr); err != nil {
		return a, err
	}
	naechste, err := h.store.GetKlassen(ctx, a.Folgejahr)
	a.FolgejahrKlassen = len(domain.OhneOberstufe(naechste))
	return a, err
}

// HandleGetPhasenstand: GET /planung/stand – läuft eine Abfrage, und ist eine Planung
// veröffentlicht? Ohne ?year= für das Schuljahr, für das gerade geplant wird.
func (h *Handler) HandleGetPhasenstand(w http.ResponseWriter, r *http.Request) {
	jahr, err := r.URL.Query().Get("year"), error(nil)
	if jahr == "" {
		jahr, err = h.store.GetPlanungsjahr(r.Context(), util.CurrentSchoolYear())
	}
	var stand phasenstand
	if err == nil {
		stand.Abfrage, err = h.store.GetAbfrage(r.Context(), jahr)
	}
	if err == nil {
		stand.Veroeffentlicht, err = h.store.GetVeroeffentlichtesJahr(r.Context())
	}
	if err != nil {
		common.Gescheitert(w, err, "Der Stand der Planung konnte nicht geladen werden.")
		return
	}
	common.RespondJSON(w, http.StatusOK, stand)
}

// veroeffentlichung: das Schuljahr und ob das Kollegium eine Mail bekommt.
type veroeffentlichung struct {
	SchoolYear string `json:"school_year"`
	Mail       bool   `json:"mail"`
}

// HandleVeroeffentlichen: POST /planung/veroeffentlichen – Lehrkräfte sehen ihre Zuteilung,
// die Abfrage ist beendet.
func (h *Handler) HandleVeroeffentlichen(w http.ResponseWriter, r *http.Request) {
	a, ok := common.Lies[veroeffentlichung](w, r)
	if !ok || !pruefeSchuljahr(w, a.SchoolYear) {
		return
	}
	err := h.store.Veroeffentliche(r.Context(), a.SchoolYear)
	if errors.Is(err, domain.ErrInzwischenAnders) {
		common.RespondError(w, http.StatusConflict, "Die Planung ist schon veröffentlicht. Es ging keine weitere E-Mail raus.")
		return
	}
	if err != nil {
		common.Gescheitert(w, err, "Die Planung konnte nicht veröffentlicht werden.")
		return
	}
	h.planungsstandGeaendert()
	titel := "Ihr Unterricht im Schuljahr " + a.SchoolYear
	h.verschicke(w, r, a.Mail, a.SchoolYear, alle, mail.Nachricht{
		Betreff: titel, Kopf: titel,
		Satz:  "Die Planung ist veröffentlicht. Unter „Mein Unterricht“ sehen Sie, welche Klassen und Fächer für Sie eingetragen sind. Ändert sich noch etwas, steht es dort sofort.",
		Knopf: "Mein Unterricht", Link: h.config.Server.Seite("/mein-unterricht"),
	})
}

// HandleZuruecknehmen: POST /planung/zuruecknehmen
func (h *Handler) HandleZuruecknehmen(w http.ResponseWriter, r *http.Request) {
	a, ok := leseAbfrage(w, r)
	if !ok {
		return
	}
	if err := h.store.NimmZurueck(r.Context(), a.SchoolYear); err != nil {
		common.Gescheitert(w, err, "Die Veröffentlichung konnte nicht zurückgenommen werden.")
		return
	}
	h.planungsstandGeaendert()
	common.Erledigt(w)
}
