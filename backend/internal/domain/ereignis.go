package domain

import (
	"cmp"
	"strings"
	"time"
)

// EreignisArt sagt, was an einem Antrag geschehen ist.
type EreignisArt string

// Die Ereignisse im Verlauf eines Antrags (Tabelle task_ereignisse, Migration 052).
const (
	EreignisEingereicht     EreignisArt = "eingereicht"
	EreignisAngefragt       EreignisArt = "angefragt"  // eine Stelle soll zustimmen
	EreignisInformiert      EreignisArt = "informiert" // eine Stelle bekommt ihn zur Kenntnis
	EreignisZugestimmt      EreignisArt = "zugestimmt"
	EreignisEinwand         EreignisArt = "einwand"
	EreignisStelleEntfernt  EreignisArt = "stelle_entfernt"
	EreignisGeaendert       EreignisArt = "geaendert"
	EreignisGenehmigt       EreignisArt = "genehmigt"
	EreignisAbgelehnt       EreignisArt = "abgelehnt"
	EreignisWiederGeoeffnet EreignisArt = "wieder_geoeffnet"
	EreignisZurueckgezogen  EreignisArt = "zurueckgezogen"
	EreignisKommentar       EreignisArt = "kommentar" // für alle Beteiligten, anders als die internen Notizen
)

// Ereignis ist ein Eintrag im Verlauf eines Antrags. Der Verlauf wird nur ergänzt: Was einmal
// geschehen ist, bleibt stehen, auch wenn der Antrag wieder geöffnet, umentschieden oder eine
// Stelle herausgenommen wird. Wer gehandelt hat, wird festgehalten, aber nicht ausgeliefert.
type Ereignis struct {
	Art    EreignisArt `json:"art"`
	Stelle string      `json:"stelle,omitempty"` // die beteiligte Stelle, bei Ereignissen einer Stelle
	Text   string      `json:"text,omitempty"`   // Kommentar, Einwand, Begründung, was geändert wurde
	Wer    string      `json:"-"`
	Zeit   *time.Time  `json:"zeit,omitempty"` // leer nur bei Altdaten ohne Zeitpunkt
	// Von: bei einer Änderung und einem Kommentar, von wem sie kommen (Lehrkraft, Schulleitung oder
	// der Name der Stelle), ausgeliefert statt der Adresse.
	Von string `json:"von,omitempty"`
}

// Wer einen Antrag ändert: die Lehrkraft, die ihn gestellt hat, oder die Schulleitung
// (RechtBearbeiten).
const (
	VonLehrkraft    = "Lehrkraft"
	VonSchulleitung = "Schulleitung"
)

// VonWem: Hat wer den Antrag der Lehrkraft (Adresse lehrkraft) geändert oder kommentiert, war es sie
// selbst oder die Schulleitung; ohne Adresse (Altdaten) bleibt es offen.
func VonWem(wer, lehrkraft string) string {
	switch {
	case strings.TrimSpace(wer) == "":
		return ""
	case strings.EqualFold(wer, lehrkraft):
		return VonLehrkraft
	}
	return VonSchulleitung
}

// VonEintragen trägt bei jeder Änderung und jedem Kommentar im Verlauf ein, von wem sie kommen (Von).
func VonEintragen(verlauf []Ereignis, lehrkraft string) {
	for i := range verlauf {
		if e := &verlauf[i]; e.Art == EreignisGeaendert || e.Art == EreignisKommentar {
			e.Von = cmp.Or(e.Stelle, VonWem(e.Wer, lehrkraft))
		}
	}
}
