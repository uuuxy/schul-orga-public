// planung_klassen.go – Planungsseite, „Vorbereiten“: die Klassen eines Schuljahres und die Kurse
// der Oberstufe, dazu „Klassen fortschreiben“ ins nächste.
package api

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"schul-orga/backend/internal/api/common"
	"schul-orga/backend/internal/api/live"
	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/store"
	"schul-orga/backend/internal/util"
)

// hoechstensKlassen je Jahrgang und Zweig; mehr ist ein Tippfehler.
const hoechstensKlassen = 20

type klassenAntwort struct {
	Gruppen   []domain.Klassengruppe `json:"gruppen"`
	Oberstufe []domain.Kursjahrgang  `json:"oberstufe"`
	// Vorjahr und wie viele Klassen es hat: Aus ihm lassen sich die Klassen fortschreiben.
	Vorjahr        string `json:"vorjahr"`
	VorjahrKlassen int    `json:"vorjahr_klassen"`
}

type klassenAnfrage struct {
	SchoolYear string `json:"school_year"`
	Jahrgang   int    `json:"jahrgang"`
	Zweig      string `json:"zweig"`
	Anzahl     int    `json:"anzahl"`
	// Stunden jedes Fachs, ab diesem Schuljahr. Fehlen sie, bleiben sie, wie sie sind.
	Stunden []domain.Fachstunden `json:"stunden"`
	// Trotzdem: auch Klassen löschen, zu denen es schon Wünsche oder Zuteilungen gibt.
	Trotzdem bool `json:"trotzdem"`
	// Zuteilungen: beim Fortschreiben mitnehmen.
	Zuteilungen bool `json:"zuteilungen"`
}

// HandleGetKlassen: GET /planung/klassen?year=
func (h *Handler) HandleGetKlassen(w http.ResponseWriter, r *http.Request) {
	jahr := schuljahrAus(r)
	antwort := klassenAntwort{Vorjahr: util.Vorjahr(jahr)}
	vorher, err := h.store.GetKlassen(r.Context(), antwort.Vorjahr)
	antwort.VorjahrKlassen = len(domain.OhneOberstufe(vorher))
	if err == nil {
		antwort.Gruppen, err = h.store.GetKlassengruppen(r.Context(), jahr)
	}
	if err == nil {
		antwort.Oberstufe, err = h.store.GetKursjahrgaenge(r.Context(), jahr)
	}
	if err != nil {
		common.Gescheitert(w, err, "Die Klassen konnten nicht geladen werden.")
		return
	}
	common.RespondJSON(w, http.StatusOK, antwort)
}

// HandlePutKlassen: PUT /planung/klassen – wie viele Klassen ein Jahrgang in einem Zweig hat, auf
// Wunsch mit den Stunden jedes Fachs. Sind wegfallende Klassen schon verplant, kommt 409, bis die
// Anfrage „trotzdem“ sagt.
func (h *Handler) HandlePutKlassen(w http.ResponseWriter, r *http.Request) {
	a, ok := leseKlassen(w, r)
	if !ok {
		return
	}
	zahl := domain.Klassenzahl{Klassengruppe: domain.Klassengruppe{Jahrgang: a.Jahrgang, Zweig: a.Zweig, Stunden: a.Stunden}, Anzahl: a.Anzahl}
	if !zahl.Gueltig() || a.Anzahl < 0 || a.Anzahl > hoechstensKlassen {
		common.RespondError(w, http.StatusBadRequest, "Jahrgang 5 bis 10, Zweig F, G, R oder H, höchstens 20 Klassen.")
		return
	}
	if len(a.Stunden) > 0 && !domain.StundenGueltig(a.Stunden) {
		common.RespondError(w, http.StatusBadRequest, "Je Fach höchstens 9 Stunden, und mindestens ein Fach braucht welche.")
		return
	}
	err := h.store.SetzeKlassenzahl(r.Context(), a.SchoolYear, zahl, a.Trotzdem)
	h.antworteKlassen(w, err, "Die Klassen konnten nicht gespeichert werden.", map[string]string{"status": "ok"})
}

type kurseAnfrage struct {
	SchoolYear string `json:"school_year"`
	domain.Kursjahrgang
	// Trotzdem: auch Kurse streichen, zu denen es schon Wünsche oder Zuteilungen gibt.
	Trotzdem bool `json:"trotzdem"`
}

// HandlePutKurse: PUT /planung/kurse – wie viele Kurse jedes Fach in einem Jahrgang der Oberstufe
// hat. Wie bei den Klassen kommt 409, solange an wegfallenden Kursen Einträge hängen.
func (h *Handler) HandlePutKurse(w http.ResponseWriter, r *http.Request) {
	a, ok := common.Lies[kurseAnfrage](w, r)
	if !ok || !pruefeSchuljahr(w, a.SchoolYear) {
		return
	}
	if !a.Gueltig() {
		common.RespondError(w, http.StatusBadRequest, "Jahrgang 11 bis 13, je Fach höchstens 20 Kurse mit 1 bis 9 Stunden.")
		return
	}
	err := h.store.SetzeKurse(r.Context(), a.SchoolYear, a.Kursjahrgang, a.Trotzdem)
	h.antworteKlassen(w, err, "Die Kurse konnten nicht gespeichert werden.", map[string]string{"status": "ok"})
}

// HandlePostKlassenvorlage: POST /planung/klassen/vorlage – die üblichen Klassen anlegen.
func (h *Handler) HandlePostKlassenvorlage(w http.ResponseWriter, r *http.Request) {
	a, ok := leseKlassen(w, r)
	if !ok {
		return
	}
	err := h.store.UebernimmKlassenvorlage(r.Context(), a.SchoolYear)
	if errors.Is(err, store.ErrKlassenVorhanden) {
		common.RespondError(w, http.StatusConflict, "Für dieses Schuljahr gibt es schon Klassen.")
		return
	}
	h.antworteKlassen(w, err, "Die Klassen konnten nicht angelegt werden.", map[string]string{"status": "ok"})
}

// HandleFortschreiben: POST /planung/fortschreiben – die Klassen des Schuljahres eine Stufe
// höher ins nächste übernehmen, auf Wunsch mit ihren Zuteilungen.
func (h *Handler) HandleFortschreiben(w http.ResponseWriter, r *http.Request) {
	a, ok := leseKlassen(w, r)
	if !ok {
		return
	}
	ergebnis, err := h.store.SchreibeKlassenFort(r.Context(), a.SchoolYear, util.Folgejahr(a.SchoolYear), a.Zuteilungen)
	h.antworteKlassen(w, err, "Die Klassen konnten nicht fortgeschrieben werden.", ergebnis)
}

// antworteKlassen meldet Erfolg auch an alle offenen Matrizen: Sie laden ihre Klassen neu. Hängen an
// dem, was wegfiele, schon Einträge, sagt sie welche, und die Oberfläche fragt nach.
func (h *Handler) antworteKlassen(w http.ResponseWriter, err error, fehler string, antwort any) {
	var belegt *store.KlassenBelegtError
	if errors.As(err, &belegt) {
		common.RespondError(w, http.StatusConflict, fmt.Sprintf("Zu %s gibt es schon %s. Sie werden mit gelöscht.",
			aufgezaehlt(belegt.Klassen), eintraegeText(belegt.Wuensche, belegt.Zuteilungen)))
		return
	}
	if err != nil {
		common.Gescheitert(w, err, fehler)
		return
	}
	h.live.AnAlle(live.Ereignis{Art: live.Klassen})
	common.RespondJSON(w, http.StatusOK, antwort)
}

func leseKlassen(w http.ResponseWriter, r *http.Request) (klassenAnfrage, bool) {
	a, ok := common.Lies[klassenAnfrage](w, r)
	return a, ok && pruefeSchuljahr(w, a.SchoolYear)
}

// aufgezaehlt nennt höchstens fünf beim Namen: „5g1, 5g2, 5g3, 5g4, 5g5 und 7 weiteren“.
func aufgezaehlt(namen []string) string {
	if len(namen) <= 6 {
		return strings.Join(namen, ", ")
	}
	return fmt.Sprintf("%s und %d weiteren", strings.Join(namen[:5], ", "), len(namen)-5)
}

// eintraegeText: „4 Wünsche und 1 Zuteilung“, ohne das, was es nicht gibt.
func eintraegeText(wuensche, zuteilungen int) string {
	teile := []string{}
	for _, t := range []struct {
		anzahl          int
		einzahl, plural string
	}{{wuensche, "Wunsch", "Wünsche"}, {zuteilungen, "Zuteilung", "Zuteilungen"}} {
		switch {
		case t.anzahl == 1:
			teile = append(teile, "1 "+t.einzahl)
		case t.anzahl > 1:
			teile = append(teile, fmt.Sprintf("%d %s", t.anzahl, t.plural))
		}
	}
	return strings.Join(teile, " und ")
}
