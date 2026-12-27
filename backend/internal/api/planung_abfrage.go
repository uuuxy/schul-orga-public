// planung_abfrage.go – Planungsseite, „Wünsche sammeln“: die Abfrage der Einsatzwünsche starten,
// ihre Frist ändern, sie beenden und an fehlende Abgaben erinnern.
//
// Mails verschickt nur, wer den Testmodus ausschaltet; er ist im Dialog eingeschaltet. Ebenso beim
// Veröffentlichen (planung_ablauf.go): Dort ist die Mail von sich aus aus.
package api

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"schul-orga/backend/internal/api/common"
	"schul-orga/backend/internal/api/live"
	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/mail"
	"schul-orga/backend/internal/util"
)

// abfrageAnfrage: Schuljahr, letzter Tag der Abfrage (JJJJ-MM-TT) und der Text der Mail, in dem
// [Frist] für das Datum steht.
type abfrageAnfrage struct {
	SchoolYear string `json:"school_year"`
	Frist      string `json:"frist"`
	Text       string `json:"text"`
	Testmodus  bool   `json:"testmodus"`
}

// versandAntwort: wie viele Mails unterwegs sind.
type versandAntwort struct {
	Gesendet int `json:"gesendet"`
}

// HandleStartAbfrage: POST /planung/abfrage – startet die Abfrage und lädt alle ein, je Schuljahr einmal.
func (h *Handler) HandleStartAbfrage(w http.ResponseWriter, r *http.Request) {
	a, ok := leseAbfrage(w, r)
	if !ok || !pruefeMailtext(w, a) {
		return
	}
	frist, ok := h.oeffneAbfrage(w, r, a, h.store.StarteAbfrage)
	if !ok {
		return
	}
	h.ladeEin(w, r, a, frist, "Einsatzwünsche %s: Abgabe bis %s", alle)
}

// HandlePutFrist: PUT /planung/abfrage – setzt die Frist neu. Eine beendete Abfrage läuft
// damit wieder; Mails gehen keine raus.
func (h *Handler) HandlePutFrist(w http.ResponseWriter, r *http.Request) {
	a, ok := leseAbfrage(w, r)
	if !ok {
		return
	}
	if _, ok := h.oeffneAbfrage(w, r, a, h.store.OeffneAbfrage); ok {
		common.Erledigt(w)
	}
}

// HandleBeendeAbfrage: POST /planung/abfrage/beenden
func (h *Handler) HandleBeendeAbfrage(w http.ResponseWriter, r *http.Request) {
	a, ok := leseAbfrage(w, r)
	if !ok {
		return
	}
	if err := h.store.BeendeAbfrage(r.Context(), a.SchoolYear); err != nil {
		common.Gescheitert(w, err, "Die Abfrage konnte nicht beendet werden.")
		return
	}
	h.planungsstandGeaendert()
	common.Erledigt(w)
}

// HandleErinnern: POST /planung/abfrage/erinnern – an alle, die noch nicht abgegeben haben.
func (h *Handler) HandleErinnern(w http.ResponseWriter, r *http.Request) {
	a, ok := leseAbfrage(w, r)
	if !ok || !pruefeMailtext(w, a) {
		return
	}
	abfrage, err := h.store.GetAbfrage(r.Context(), a.SchoolYear)
	if err != nil {
		common.Gescheitert(w, err, "Der Stand der Abfrage konnte nicht geprüft werden.")
		return
	}
	if !abfrage.Laeuft {
		common.RespondError(w, http.StatusConflict, "Die Abfrage läuft nicht, es gibt nichts zu erinnern.")
		return
	}
	h.ladeEin(w, r, a, *abfrage.Frist, "Erinnerung: Einsatzwünsche %s bis %s", func(l domain.Planungslehrkraft) bool { return l.AbgegebenAm == nil })
}

// planungsstandGeaendert: Offene Fenster zeigen sofort, ob die Abfrage läuft und die Planung veröffentlicht ist.
func (h *Handler) planungsstandGeaendert() {
	h.live.AnAlle(live.Ereignis{Art: live.Planungsstand})
}

// oeffneAbfrage prüft die Frist und öffnet die Abfrage (starten oder wieder öffnen) bis zum Ende dieses
// Tages. Für ein veröffentlichtes Schuljahr geht das nicht: Dort steht die Zuteilung schon fest.
func (h *Handler) oeffneAbfrage(w http.ResponseWriter, r *http.Request, a abfrageAnfrage, oeffnen func(context.Context, string, time.Time) error) (time.Time, bool) {
	tag, err := time.ParseInLocation("2006-01-02", a.Frist, time.Local)
	frist := tag.AddDate(0, 0, 1).Add(-time.Second)
	if err != nil || frist.Before(time.Now()) {
		common.RespondError(w, http.StatusBadRequest, "Die Frist muss ein Tag ab heute sein.")
		return frist, false
	}
	veroeffentlicht, err := h.store.VeroeffentlichtAm(r.Context(), a.SchoolYear)
	if err == nil && veroeffentlicht != nil {
		common.RespondError(w, http.StatusConflict, "Die Planung ist veröffentlicht. Nehmen Sie sie zuerst zurück.")
		return frist, false
	}
	if err == nil {
		err = oeffnen(r.Context(), a.SchoolYear, frist)
	}
	if errors.Is(err, domain.ErrInzwischenAnders) {
		common.RespondError(w, http.StatusConflict, "Die Abfrage ist schon gestartet. Es ging keine weitere E-Mail raus.")
		return frist, false
	}
	if err != nil {
		common.Gescheitert(w, err, "Die Abfrage konnte nicht gespeichert werden.")
		return frist, false
	}
	h.planungsstandGeaendert()
	return frist, true
}

// ladeEin schickt den Text der Schulleitung mit einem Knopf zu den Einsatzwünschen, im Testmodus nicht.
func (h *Handler) ladeEin(w http.ResponseWriter, r *http.Request, a abfrageAnfrage, frist time.Time, betreff string, an func(domain.Planungslehrkraft) bool) {
	datum := frist.Format("02.01.2006")
	titel := fmt.Sprintf(betreff, a.SchoolYear, datum)
	h.verschicke(w, r, !a.Testmodus, a.SchoolYear, an, mail.Nachricht{
		Betreff: titel, Kopf: titel, Satz: strings.ReplaceAll(a.Text, "[Frist]", datum),
		Knopf: "Einsatzwünsche eintragen", Link: h.config.Server.Seite("/meine-wuensche"),
	})
}

func alle(domain.Planungslehrkraft) bool { return true }

// verschicke schreibt allen Lehrkräften mit Adresse, für die an(…) gilt, und antwortet mit der Zahl;
// ohne senden geht nichts raus.
func (h *Handler) verschicke(w http.ResponseWriter, r *http.Request, senden bool, jahr string, an func(domain.Planungslehrkraft) bool, n mail.Nachricht) {
	var antwort versandAntwort
	if !senden {
		common.RespondJSON(w, http.StatusOK, antwort)
		return
	}
	lehrkraefte, err := h.store.GetPlanungslehrkraefte(r.Context(), jahr)
	if err != nil {
		common.Gescheitert(w, err, "Die Adressen konnten nicht geladen werden, es ging keine E-Mail raus.")
		return
	}
	for _, l := range lehrkraefte {
		if l.Email == "" || !an(l) {
			continue
		}
		if err := h.notifier.Senden(l.Email, n); err != nil {
			slog.Warn("Planungsmail fehlgeschlagen", "kuerzel", l.Kuerzel, "error", err)
			continue
		}
		antwort.Gesendet++
	}
	slog.Info("Planungsmails eingereiht", "school_year", jahr, "anzahl", antwort.Gesendet)
	common.RespondJSON(w, http.StatusOK, antwort)
}

func leseAbfrage(w http.ResponseWriter, r *http.Request) (abfrageAnfrage, bool) {
	a, ok := common.Lies[abfrageAnfrage](w, r)
	return a, ok && pruefeSchuljahr(w, a.SchoolYear)
}

func pruefeMailtext(w http.ResponseWriter, a abfrageAnfrage) bool {
	if !a.Testmodus && strings.TrimSpace(a.Text) == "" {
		common.RespondError(w, http.StatusBadRequest, "Der Text der E-Mail fehlt.")
		return false
	}
	return true
}

// pruefeSchuljahr antwortet mit 400, wenn das Schuljahr fehlt oder nicht das Format JJ/JJ hat.
func pruefeSchuljahr(w http.ResponseWriter, jahr string) bool {
	if !util.IstSchuljahr(jahr) {
		common.RespondError(w, http.StatusBadRequest, "Das Schuljahr muss die Form JJ/JJ haben, etwa 26/27.")
		return false
	}
	return true
}
