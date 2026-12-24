// Package stunden ist die eine Stundenquelle der Planung (docs/ERLEDIGT.md, Schritt 4): das
// Soll einer Lehrkraft und die Wochenstunden einer Zelle (Fach in einer Klasse). Planungsseite,
// Untis-Export und Auslastung rechnen nur hiermit; die Oberfläche bekommt die Stunden je
// Zelle fertig vom Server und summiert sie nur.
package stunden

import (
	"fmt"
	"math"

	"schul-orga/backend/internal/domain"
)

// Zelle: ein Fach in einer Klasse.
type Zelle struct {
	ClassID   int
	SubjectID string
}

// Tafel kennt die Wochenstunden jeder Zelle. Zellen ohne Stunden fehlen.
type Tafel map[Zelle]int

// Soll ist Deputat minus Reduzierung, nie unter null. Ohne Deputat gibt es kein Soll (nil):
// Eine angenommene Zahl wäre für Teilzeitkräfte und jede Schulform falsch.
func Soll(s domain.LehrkraftStunden) *float64 {
	if s.Deputat == nil {
		return nil
	}
	soll := math.Max(0, *s.Deputat-s.Reduzierung)
	return &soll
}

// NeueTafel rechnet die Stunden jeder Zelle aus der Stundentafel (Jahrgang, Zweig, Fach); in der
// Oberstufe bringt jeder Kurs seine Stunden mit.
func NeueTafel(m *domain.MatrixData) Tafel {
	t := Tafel{}
	if m == nil {
		return t
	}
	tafel := stundentafel(m.CurriculumHours)
	for _, cls := range m.Classes {
		jahrgang, zweig := jahrgangUndZweig(cls.Name)
		for _, sub := range m.Subjects {
			if h := tafel[tafelSchluessel{jahrgang, zweig, normiert(sub.ID)}]; h > 0 {
				t[Zelle{cls.ID, sub.ID}] = h
			}
		}
	}
	for _, k := range m.Kurse {
		t[Zelle{k.ClassID, k.SubjectID}] = k.Stunden
	}
	return t
}

// Stunden einer Zelle, 0 wenn sie in keiner Stundentafel steht.
func (t Tafel) Stunden(classID int, subjectID string) int {
	return t[Zelle{classID, subjectID}]
}

// JeZelle ist die Tafel für die Oberfläche: „Klassen-ID-Fach“ → Stunden.
func (t Tafel) JeZelle() map[string]int {
	out := make(map[string]int, len(t))
	for z, h := range t {
		out[fmt.Sprintf("%d-%s", z.ClassID, z.SubjectID)] = h
	}
	return out
}

// Bilanz: alle Stunden der Tafel und davon die in Zellen mit einer Zuteilung. Zwei
// Lehrkräfte in derselben Zelle zählen einmal, der Rest ist das, was noch offen ist.
func (t Tafel) Bilanz(zuteilungen []domain.Zuteilung) (bedarf, verteilt int) {
	for _, h := range t {
		bedarf += h
	}
	gezaehlt := make(map[Zelle]bool, len(zuteilungen))
	for _, z := range zuteilungen {
		zelle := Zelle{z.ClassID, z.SubjectID}
		if !gezaehlt[zelle] {
			gezaehlt[zelle] = true
			verteilt += t[zelle]
		}
	}
	return bedarf, verteilt
}
