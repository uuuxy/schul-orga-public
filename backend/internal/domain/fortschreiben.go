// fortschreiben.go – Welche Klassen es im nächsten Schuljahr gibt und was aus einer Klasse wird.
package domain

import (
	"regexp"
	"strconv"
	"strings"
)

var classRegex = regexp.MustCompile(`^(\d+)([A-Za-z]+)(\d*)$`)

// gradeProgression: welcher Jahrgang auf welchen folgt. Nach 6 und 10 endet eine Klasse; in der
// Oberstufe laufen nur die Kurse der Q-Phase im nächsten Jahr weiter, nach der E-Phase wählt man neu.
var gradeProgression = map[int]int{
	5:  6,
	7:  8,
	8:  9,
	9:  10,
	12: 13,
}

// NextClassName verarbeitet den Roll-over für eine Klasse nach festen Regeln.
// Klasse 5 -> 6. Klasse 6 -> "". Klasse 7,8,9 -> +1. Klasse 10 -> "". Kurse 12GK1 -> 13GK1.
// Gibt einen leeren String zurück, falls der Zyklus endet oder kein Match vorliegt.
func NextClassName(name string) string {
	matches := classRegex.FindStringSubmatch(name)
	if len(matches) < 3 {
		return ""
	}

	gradeStr := matches[1]
	branch := matches[2]
	sub := matches[3]

	grade, err := strconv.Atoi(gradeStr)
	if err != nil {
		return ""
	}

	nextGrade, ok := gradeProgression[grade]
	if !ok {
		return ""
	}

	return strconv.Itoa(nextGrade) + branch + sub
}

// Zweigbuchstabe aus dem Namen: „5g1“ → G. Leer, wenn der Name anders aufgebaut ist.
func Zweigbuchstabe(klasse string) string {
	teile := classRegex.FindStringSubmatch(klasse)
	if len(teile) < 3 {
		return ""
	}
	return strings.ToUpper(teile[2][:1])
}

// Folgeklasse: eine Klasse des nächsten Schuljahres und die (Aus), der sie folgt oder gleicht.
type Folgeklasse struct {
	Class
	Aus int
}

// FolgejahrKlassen liefert die Klassen des nächsten Schuljahres: Jede Klasse rückt eine Stufe auf,
// solange es für die Stufe eine Stundentafel gibt (gibtEs; 9h1 endet, 9r1 wird 10r1). In die Stufen,
// die niemand von unten erreicht (5, 7, E-Phase und Q1/Q2), kommen so viele neue wie bisher.
func FolgejahrKlassen(klassen []Class, gibtEs func(jahrgang int, zweig string) bool) []Folgeklasse {
	erreichbar := map[int]bool{}
	for _, naechster := range gradeProgression {
		erreichbar[naechster] = true
	}
	neu := []Folgeklasse{}
	for _, k := range klassen {
		if !erreichbar[k.GradeLevel] {
			neu = append(neu, Folgeklasse{Class{Name: k.Name, GradeLevel: k.GradeLevel, SchoolType: k.SchoolType}, k.ID})
		}
		name, naechster := NextClassName(k.Name), gradeProgression[k.GradeLevel]
		if name != "" && (k.SchoolType == Oberstufe || gibtEs(naechster, Zweigbuchstabe(name))) {
			neu = append(neu, Folgeklasse{Class{Name: name, GradeLevel: naechster, SchoolType: k.SchoolType}, k.ID})
		}
	}
	return neu
}
