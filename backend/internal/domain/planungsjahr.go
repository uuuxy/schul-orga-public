// planungsjahr.go – Was zu einem Schuljahr der Planung gehört: Klassen, Abfrage der
// Einsatzwünsche, Abgaben und Fortschreibung (Planungsseite, docs/ERLEDIGT.md, Schritt 5).
package domain

import (
	"fmt"
	"time"
)

// Schulformen nach Kennbuchstabe des Zweigs, wie die Klassen sie führen (classes.school_type).
var schulformen = map[string]string{"F": "Förderstufe", "G": "Gymnasium", "R": "Realschule", "H": "Hauptschule"}

// Klassengruppe: die Klassen eines Jahrgangs in einem Zweig, etwa 5g1 bis 5g6, und die Stunden, die
// jede von ihnen in jedem Fach hat.
type Klassengruppe struct {
	Jahrgang int           `json:"jahrgang"`
	Zweig    string        `json:"zweig"`
	Klassen  []string      `json:"klassen"`
	Stunden  []Fachstunden `json:"stunden"`
}

// Gueltig: Jahrgang 5 bis 10 in einem der vier Zweige.
func (g Klassengruppe) Gueltig() bool {
	return g.Jahrgang >= 5 && g.Jahrgang <= 10 && schulformen[g.Zweig] != ""
}

// Schulform des Zweigs, etwa „Gymnasium“ für G.
func (g Klassengruppe) Schulform() string { return schulformen[g.Zweig] }

// Klassenname der n-ten Klasse: 5g1. Der Zweig steht klein, wie auf den Listen der Schule.
func (g Klassengruppe) Klassenname(n int) string {
	return fmt.Sprintf("%d%c%d", g.Jahrgang, g.Zweig[0]+('a'-'A'), n)
}

// Klassengruppen fasst Klassen nach Jahrgang und Zweig zusammen, in der Reihenfolge der Liste. Die
// Oberstufe fehlt: Sie hat Kurse (Kursjahrgaenge).
func Klassengruppen(klassen []Class, faecher []Subject, tafel []CurriculumHour) []Klassengruppe {
	gruppen := []Klassengruppe{}
	for _, k := range OhneOberstufe(klassen) {
		zweig := Zweigbuchstabe(k.Name)
		n := len(gruppen)
		if n == 0 || gruppen[n-1].Jahrgang != k.GradeLevel || gruppen[n-1].Zweig != zweig {
			gruppen = append(gruppen, Klassengruppe{Jahrgang: k.GradeLevel, Zweig: zweig, Stunden: stundenIn(k.GradeLevel, zweig, faecher, tafel)})
			n++
		}
		gruppen[n-1].Klassen = append(gruppen[n-1].Klassen, k.Name)
	}
	return gruppen
}

// Klassenzahl: So viele Klassen hat ein Jahrgang in einem Zweig. Ohne Stunden bleiben die, die
// gelten.
type Klassenzahl struct {
	Klassengruppe
	Anzahl int
}

// Klassenvorlage der Schule für ein Jahr, in dem noch keine Klasse angelegt ist.
func Klassenvorlage() []Klassenzahl {
	stufen := []struct {
		zweig            string
		von, bis, anzahl int
	}{{"F", 5, 6, 4}, {"G", 5, 10, 6}, {"R", 7, 10, 3}, {"H", 7, 9, 2}}
	vorlage := []Klassenzahl{}
	for _, s := range stufen {
		for jahrgang := s.von; jahrgang <= s.bis; jahrgang++ {
			vorlage = append(vorlage, Klassenzahl{Klassengruppe{Jahrgang: jahrgang, Zweig: s.zweig}, s.anzahl})
		}
	}
	return vorlage
}

// Abfrage der Einsatzwünsche eines Schuljahres. Ohne Frist wurde sie nie gestartet.
type Abfrage struct {
	SchoolYear string     `json:"school_year"`
	Laeuft     bool       `json:"laeuft"`
	Frist      *time.Time `json:"frist"`
}

// Fortschreibung: was „Klassen fortschreiben“ im nächsten Schuljahr angelegt hat.
type Fortschreibung struct {
	SchoolYear  string `json:"school_year"`
	Klassen     int    `json:"klassen"`
	Kurse       int    `json:"kurse"`
	Zuteilungen int    `json:"zuteilungen"`
	// Ausgelassen: Zuteilungen ohne Platz im neuen Jahr (Klasse läuft aus, fehlt oder ist vergeben).
	Ausgelassen int `json:"ausgelassen"`
}
