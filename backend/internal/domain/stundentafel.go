// stundentafel.go – Wie viele Stunden jedes Fach in den Klassen eines Jahrgangs hat. In der Oberstufe
// bringt jeder Kurs seine Stunden selbst mit (oberstufe.go).
package domain

import "slices"

// hoechstensStunden je Fach und Woche; mehr ist ein Tippfehler.
const hoechstensStunden = 9

// Fachstunden: So viele Stunden in der Woche hat ein Fach. Bei 0 hat es der Jahrgang nicht.
type Fachstunden struct {
	SubjectID string `json:"subject_id"`
	Fach      string `json:"fach"`
	Stunden   int    `json:"stunden"`
}

// StundenGueltig: jede Zahl im Rahmen, und mindestens ein Fach hat Stunden.
func StundenGueltig(faecher []Fachstunden) bool {
	ausserhalb := func(f Fachstunden) bool { return f.Stunden < 0 || f.Stunden > hoechstensStunden }
	hatStunden := func(f Fachstunden) bool { return f.Stunden > 0 }
	return !slices.ContainsFunc(faecher, ausserhalb) && slices.ContainsFunc(faecher, hatStunden)
}

// stundenIn zählt alle Fächer mit ihren Stunden auf, die der Jahrgang hat, zuerst. Das Tutorium gibt
// es nur in der Oberstufe.
func stundenIn(jahrgang int, zweig string, faecher []Subject, tafel []CurriculumHour) []Fachstunden {
	mit, ohne := []Fachstunden{}, []Fachstunden{}
	for _, f := range faecher {
		i := slices.IndexFunc(tafel, func(h CurriculumHour) bool {
			return h.Grade == jahrgang && h.Branch == zweig && h.SubjectID == f.ID
		})
		switch {
		case f.ID == tutorium:
		case i < 0:
			ohne = append(ohne, Fachstunden{SubjectID: f.ID, Fach: f.Name})
		default:
			mit = append(mit, Fachstunden{SubjectID: f.ID, Fach: f.Name, Stunden: tafel[i].HoursPerWeek})
		}
	}
	return slices.Concat(mit, ohne)
}
