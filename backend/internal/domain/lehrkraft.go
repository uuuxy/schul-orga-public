package domain

import (
	"cmp"
	"errors"
	"regexp"
	"strings"
)

// Lehrkraft: wer zum Kollegium gehört, mit Adresse und Kürzel, beides einmalig. Eingetragen wird sie
// unter Einstellungen → Lehrkräfte. Wer sich nur anmeldet (Sekretariat, Hausmeister), ist keine.
type Lehrkraft struct {
	ID int `json:"id"`
	// Leer, solange nur der Import der Fächer sie kennt: Er nennt Kürzel, keine Adressen.
	Email    string `json:"email"`
	Kuerzel  string `json:"kuerzel"`
	Vorname  string `json:"vorname"`
	Nachname string `json:"nachname"`
}

// Planungslehrkraft: eine Lehrkraft in der Planung, mit ihren Fächern und dem, was sie für das
// Schuljahr angegeben hat.
type Planungslehrkraft struct {
	Lehrkraft
	Faecher []string `json:"faecher"`
	Einsatzwuensche
}

var kuerzelMuster = regexp.MustCompile(`^[A-ZÄÖÜ][A-ZÄÖÜ0-9]{0,9}$`)

// Bereinigt liefert die Angaben, wie sie gespeichert werden, oder warum es nicht geht.
func (l Lehrkraft) Bereinigt() (Lehrkraft, error) {
	l.Email = strings.ToLower(strings.TrimSpace(l.Email))
	l.Kuerzel = strings.ToUpper(strings.TrimSpace(l.Kuerzel))
	l.Vorname, l.Nachname = strings.TrimSpace(l.Vorname), strings.TrimSpace(l.Nachname)
	if !IstAdresse(l.Email) {
		return l, errors.New("Die E-Mail-Adresse ist nicht vollständig.")
	}
	if !kuerzelMuster.MatchString(l.Kuerzel) {
		return l, errors.New("Ein Kürzel besteht aus höchstens zehn Buchstaben und Ziffern.")
	}
	return l, nil
}

// KuerzelOderName: wie jemand im Antrag heißt. Ohne Kürzel steht dort der Name vor dem @.
func KuerzelOderName(kuerzel, email string) string {
	if kuerzel != "" {
		return kuerzel
	}
	name, _, _ := strings.Cut(email, "@")
	return name
}

// Kollegiumsabgleich: was der Import einer Liste ändert.
type Kollegiumsabgleich struct {
	Neu          []Lehrkraft           `json:"neu"`
	Geaendert    []GeaenderteLehrkraft `json:"geaendert"`
	Entfernt     []Lehrkraft           `json:"entfernt"`
	Unveraendert int                   `json:"unveraendert"`
}

// GeaenderteLehrkraft: die neuen Angaben und, wenn es ein anderes wird, das bisherige Kürzel.
type GeaenderteLehrkraft struct {
	Lehrkraft
	KuerzelBisher string `json:"kuerzel_bisher,omitempty"`
}

// VergleicheKollegium stellt die Liste dem heutigen Kollegium gegenüber. Es zählt die Adresse; wer
// noch keine hat, bleibt.
func VergleicheKollegium(heute, liste []Lehrkraft) Kollegiumsabgleich {
	a := Kollegiumsabgleich{Neu: []Lehrkraft{}, Geaendert: []GeaenderteLehrkraft{}, Entfernt: []Lehrkraft{}}
	nachAdresse := make(map[string]Lehrkraft, len(heute))
	for _, l := range heute {
		nachAdresse[l.Email] = l
	}
	inListe := make(map[string]bool, len(liste))
	for _, neu := range liste {
		inListe[neu.Email] = true
		alt, gibtEs := nachAdresse[neu.Email]
		// Eine Liste ohne Namen löscht die eingetragenen nicht.
		neu.ID, neu.Vorname, neu.Nachname = alt.ID, cmp.Or(neu.Vorname, alt.Vorname), cmp.Or(neu.Nachname, alt.Nachname)
		switch {
		case !gibtEs:
			a.Neu = append(a.Neu, neu)
		case alt.Kuerzel != neu.Kuerzel:
			a.Geaendert = append(a.Geaendert, GeaenderteLehrkraft{Lehrkraft: neu, KuerzelBisher: alt.Kuerzel})
		case alt != neu:
			a.Geaendert = append(a.Geaendert, GeaenderteLehrkraft{Lehrkraft: neu})
		default:
			a.Unveraendert++
		}
	}
	for _, l := range heute {
		if l.Email != "" && !inListe[l.Email] {
			a.Entfernt = append(a.Entfernt, l)
		}
	}
	return a
}
