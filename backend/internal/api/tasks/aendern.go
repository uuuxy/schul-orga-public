// aendern.go – Einen Antrag ändern, über das Formular, mit dem er gestellt wurde: die Lehrkraft
// ihren eigenen, die Schulleitung jeden, beide vor der Entscheidung (domain.RechtBearbeiten,
// geprüft von Antragsrecht). Geprüft wird wie beim Einreichen. Was sich ändert, steht im
// Verlauf; die Beteiligten erfahren es daraus (melder.go) und können ihre Antwort ändern. Braucht der
// Antrag danach andere Stellen, etwa eine andere Zweigleitung, wechseln sie mit (stellenwechsel).
package tasks

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"time"

	"schul-orga/backend/internal/api/auth"
	"schul-orga/backend/internal/api/common"
	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/util"
)

// FormularLaden gibt dem Formular den Antrag zum Bearbeiten (GET /api/tasks/{id}/formular).
func (h *Handler) FormularLaden(w http.ResponseWriter, r *http.Request) {
	util.SetNoCacheHeaders(w)
	common.RespondJSON(w, http.StatusOK, AntragAus(r).ToFormularDTO())
}

// UpdateTask ändert einen Antrag mit allem, was das Formular schickt (PUT /api/tasks/{id}). Wer
// ihn gestellt hat, die Antragsart und der Stand bleiben. Die Anhänge sind danach genau die
// mitgeschickten: Ein vorhandener, der fehlt, ist entfernt.
func (h *Handler) UpdateTask(w http.ResponseWriter, r *http.Request) {
	alt := AntragAus(r)
	eingabe, ok := common.Lies[domain.Task](w, r)
	if !ok {
		return
	}
	neu := uebernehmen(*alt, eingabe)
	if err := angabenPruefen(&neu, alt.DueDate); err != nil {
		common.RespondError(w, http.StatusBadRequest, err.Error())
		return
	}
	stellen, err := h.stellenwechsel(r.Context(), *alt, neu)
	if err != nil {
		antwortAufAenderungsFehler(w, alt.ID, err)
		return
	}
	anhaenge := anhangIDs(eingabe.Attachments)
	aenderung := domain.Ereignis{Wer: auth.Adresse(r), Text: geaenderteAngaben(*alt, neu, anhaenge)}
	if err := h.store.UpdateTask(r.Context(), neu, anhaenge, stellen, aenderung); err != nil {
		antwortAufAenderungsFehler(w, alt.ID, err)
		return
	}
	// Die Mails folgen aus dem Verlauf (melder.go), die Live-Aktualisierung stößt ihn an.
	h.Geaendert()
	common.Erledigt(w)
}

func antwortAufAenderungsFehler(w http.ResponseWriter, id int, err error) {
	switch {
	case errors.Is(err, domain.ErrNotEditable):
		common.RespondError(w, http.StatusConflict, "Über den Antrag ist inzwischen entschieden. Ändern lässt er sich nur vorher.")
	case errors.Is(err, domain.ErrInzwischenAnders):
		common.RespondError(w, http.StatusConflict, "Jemand anderes hat den Antrag inzwischen geändert. Bitte öffnen Sie ihn noch einmal.")
	case errors.Is(err, domain.ErrAnhangFehlt):
		common.RespondError(w, http.StatusConflict, anhangFehlt)
	default:
		common.Gescheitert(w, fmt.Errorf("antrag %d: %w", id, err), "Die Änderungen konnten nicht gespeichert werden. Bitte versuchen Sie es noch einmal.")
	}
}

// uebernehmen: Aus dem Formular kommen die Angaben, der Termin und die Bestätigungen; wer den
// Antrag gestellt hat, seine Art und sein Stand bleiben, wie sie gespeichert sind. Mit kommt auch, welche
// Fassung das Formular vor sich hatte.
func uebernehmen(alt, eingabe domain.Task) domain.Task {
	neu := alt
	neu.Title, neu.Description = eingabe.Title, eingabe.Description
	neu.Class, neu.DueDate, neu.Details = eingabe.Class, eingabe.DueDate, eingabe.Details
	neu.ScheduleMatched, neu.ComplianceVerified, neu.Fassung = eingabe.ScheduleMatched, eingabe.ComplianceVerified, eingabe.Fassung
	return neu
}

// anhangIDs sammelt die Nummern der Anhänge, leere Einträge fallen weg.
func anhangIDs(anhaenge []domain.Attachment) []int {
	ids := []int{}
	for _, a := range anhaenge {
		if a.ID != 0 {
			ids = append(ids, a.ID)
		}
	}
	return ids
}

// ohne: die Nummern aus ids, die nicht in weg stehen.
func ohne(ids, weg []int) []int {
	rest := []int{}
	for _, id := range ids {
		if !slices.Contains(weg, id) {
			rest = append(rest, id)
		}
	}
	return rest
}

// geaenderteAngaben nennt für den Verlauf, was eine Änderung ändert, etwa „Termin, Angaben,
// 1 neuer Anhang“. Leer, wenn sie nichts ändert.
func geaenderteAngaben(alt, neu domain.Task, anhaenge []int) string {
	var teile []string
	for _, f := range []struct {
		name      string
		geaendert bool
	}{
		{"Titel", alt.Title != neu.Title},
		{"Beschreibung", alt.Description != neu.Description},
		{"Klasse", alt.Class != neu.Class},
		{"Termin", tag(alt.DueDate) != tag(neu.DueDate)},
		{"Angaben", !gleicheAngaben(alt.Details, neu.Details)},
	} {
		if f.geaendert {
			teile = append(teile, f.name)
		}
	}
	vorher := anhangIDs(alt.Attachments)
	teile = append(teile, anzahl(len(ohne(anhaenge, vorher)), "neuer Anhang", "neue Anhänge")...)
	teile = append(teile, anzahl(len(ohne(vorher, anhaenge)), "Anhang entfernt", "Anhänge entfernt")...)
	return strings.Join(teile, ", ")
}

// anzahl: „1 neuer Anhang“, „2 neue Anhänge“, bei null nichts.
func anzahl(n int, einer, mehrere string) []string {
	switch {
	case n == 1:
		return []string{"1 " + einer}
	case n > 1:
		return []string{fmt.Sprintf("%d %s", n, mehrere)}
	}
	return nil
}

// tag: der Termin als Kalendertag; ohne Termin leer.
func tag(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.UTC().Format("2006-01-02")
}

// gleicheAngaben vergleicht die Angaben des Formulars als JSON, unabhängig von Reihenfolge und
// Schreibweise; was sich nicht lesen lässt, als Text.
func gleicheAngaben(a, b string) bool {
	var x, y any
	if json.Unmarshal([]byte(a), &x) != nil || json.Unmarshal([]byte(b), &y) != nil {
		return a == b
	}
	return reflect.DeepEqual(x, y)
}
