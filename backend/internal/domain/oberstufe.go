// oberstufe.go – Die Oberstufe plant Kurse statt Klassen: Wie viele es sind, sagt je Jahrgang und
// Fach die Kurswahl. Die Spalten der Matrix zählen deshalb Kurse. ET1 ist in der E-Phase der erste
// Kurs jedes Fachs, meist im Tutorium ET1; in der Q-Phase ist 12GK3 der dritte Grundkurs, 12LK1 der
// erste Leistungskurs und 12T2 das zweite Tutorium.
package domain

import (
	"fmt"
	"slices"
	"strings"
)

// Oberstufe steht als Schulform an den Spalten der Kurse (classes.school_type).
const Oberstufe = "Oberstufe"

// OhneOberstufe lässt nur die Klassen übrig.
func OhneOberstufe(klassen []Class) []Class {
	return slices.DeleteFunc(slices.Clone(klassen), func(k Class) bool { return k.SchoolType == Oberstufe })
}

// tutorium: Kennung des Fachs, das in der Oberstufe an die Stelle der Klassenleitung tritt.
const tutorium = "TUT"

const (
	ePhase          = 11
	letzterJahrgang = 13
	// hoechstensKurse je Fach und Art; mehr ist ein Tippfehler.
	hoechstensKurse = 20
	// leistungskursStunden sind vorgeschrieben (OAVO § 13).
	leistungskursStunden = 5
)

// kursstunden: die Fächer der Oberstufe mit den üblichen Wochenstunden in der E-Phase (OAVO,
// Anlage 6) und im Grundkurs (§ 13 Abs. 6). Wo die Schule entscheiden darf, stellt sie es je Jahrgang um.
var kursstunden = map[string]struct{ ePhase, grundkurs int }{
	tutorium: {1, 1},
	"D":      {3, 4}, "M": {4, 4},
	"E": {3, 3}, "F": {3, 3}, "L": {3, 3}, "SPA": {3, 3},
	"G": {2, 3}, "GEO": {2, 3}, "POWI": {2, 3},
	"BIO": {2, 3}, "CH": {2, 3}, "PH": {2, 3}, "INFO": {2, 3},
	"KU": {2, 2}, "MU": {2, 2}, "DSP": {2, 2},
	"ETHI": {2, 2}, "REV": {2, 2}, "RKA": {2, 2}, "SPO": {2, 2},
}

// Kurs ist eine Zelle der Oberstufe: ein Fach in einer Spalte der Matrix, mit seinen Wochenstunden.
type Kurs struct {
	ClassID   int
	Spalte    string
	Jahrgang  int
	SubjectID string
	Stunden   int
}

// Kurszahl: wie viele Kurse ein Fach in einem Jahrgang hat. Kurse sind in der Q-Phase die
// Grundkurse, beim Tutorium die Tutorien; Stunden hat jeder von ihnen, ein Leistungskurs immer fünf.
type Kurszahl struct {
	SubjectID      string `json:"subject_id"`
	Fach           string `json:"fach"`
	Kurse          int    `json:"kurse"`
	Leistungskurse int    `json:"leistungskurse"`
	Stunden        int    `json:"stunden"`
}

// Kursjahrgang: E-Phase (11), Q1/Q2 (12) oder Q3/Q4 (13) mit den Kursen jedes Fachs.
type Kursjahrgang struct {
	Jahrgang int        `json:"jahrgang"`
	Kurse    []Kurszahl `json:"kurse"`
}

// Gueltig: ein Jahrgang der Oberstufe mit ihren Fächern, jede Zahl im Rahmen.
func (j Kursjahrgang) Gueltig() bool {
	return j.Jahrgang >= ePhase && j.Jahrgang <= letzterJahrgang && !slices.ContainsFunc(j.Kurse, func(k Kurszahl) bool {
		_, bekannt := kursstunden[k.SubjectID]
		ohneLeistungskurs := j.Jahrgang == ePhase || k.SubjectID == tutorium
		return !bekannt || k.Kurse < 0 || k.Kurse > hoechstensKurse || k.Leistungskurse < 0 || k.Leistungskurse > hoechstensKurse ||
			k.Stunden < 1 || k.Stunden > 9 || (ohneLeistungskurs && k.Leistungskurse > 0)
	})
}

// Einzeln zählt jeden Kurs des Jahrgangs für sich auf.
func (j Kursjahrgang) Einzeln() []Kurs {
	kurse := []Kurs{}
	dazu := func(fach, art string, anzahl, stunden int) {
		for n := 1; n <= anzahl; n++ {
			kurse = append(kurse, Kurs{Spalte: kursspalte(j.Jahrgang, art, n), Jahrgang: j.Jahrgang, SubjectID: fach, Stunden: stunden})
		}
	}
	for _, k := range j.Kurse {
		art := "GK"
		if j.Jahrgang == ePhase || k.SubjectID == tutorium {
			art = "T"
		}
		dazu(k.SubjectID, art, k.Kurse, k.Stunden)
		dazu(k.SubjectID, "LK", k.Leistungskurse, leistungskursStunden)
	}
	return kurse
}

func kursspalte(jahrgang int, art string, n int) string {
	if jahrgang == ePhase {
		return fmt.Sprintf("E%s%d", art, n)
	}
	return fmt.Sprintf("%d%s%d", jahrgang, art, n)
}

// Kursjahrgaenge fasst die Kurse eines Schuljahres zusammen: jeder Jahrgang mit allen Fächern der
// Oberstufe, das Tutorium zuerst. Ein Fach ohne Kurs steht mit 0 und den üblichen Stunden da.
func Kursjahrgaenge(faecher []Subject, kurse []Kurs) []Kursjahrgang {
	faecher = slices.DeleteFunc(slices.Clone(faecher), func(f Subject) bool { _, bekannt := kursstunden[f.ID]; return !bekannt })
	slices.SortStableFunc(faecher, func(a, b Subject) int { return rangImJahrgang(a) - rangImJahrgang(b) })
	jahrgaenge := []Kursjahrgang{}
	for jahrgang := ePhase; jahrgang <= letzterJahrgang; jahrgang++ {
		j := Kursjahrgang{Jahrgang: jahrgang, Kurse: []Kurszahl{}}
		for _, f := range faecher {
			j.Kurse = append(j.Kurse, kurszahl(f, jahrgang, kurse))
		}
		jahrgaenge = append(jahrgaenge, j)
	}
	return jahrgaenge
}

func rangImJahrgang(f Subject) int {
	if f.ID == tutorium {
		return 0
	}
	return 1
}

func kurszahl(f Subject, jahrgang int, kurse []Kurs) Kurszahl {
	zahl := Kurszahl{SubjectID: f.ID, Fach: f.Name, Stunden: kursstunden[f.ID].grundkurs}
	if jahrgang == ePhase {
		zahl.Stunden = kursstunden[f.ID].ePhase
	}
	for _, k := range kurse {
		switch {
		case k.Jahrgang != jahrgang || k.SubjectID != f.ID:
		case strings.Contains(k.Spalte, "LK"):
			zahl.Leistungskurse++
		default:
			zahl.Kurse++
			zahl.Stunden = k.Stunden
		}
	}
	return zahl
}
