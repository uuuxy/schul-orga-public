// zweige.go – Die Zweige der Schule: welche Klassen zu welchem gehören und wer sie leitet. Daran
// hängt, welche Zweigleitung einen Antrag bekommt und welche Termine sie unter „Mein Zweig“ sieht.
package domain

import (
	"regexp"
	"slices"
	"strings"
	"time"
)

// ArtZweig: Abteilungen dieser Art sind Zweige, alle übrigen sind Stellen.
const ArtZweig = "zweig"

// KlasseGanzeSchule steht als Klasse an einer Veranstaltung ohne Klassen (klassen.ts im
// Frontend): Sie betrifft die ganze Schule.
const KlasseGanzeSchule = "Schulveranstaltung"

// KlassenText: die Klassen zum Lesen, wie in der Oberfläche (klassenText in utils/klassen.ts).
func KlassenText(klassen string) string {
	if klassen == KlasseGanzeSchule {
		return "ganze Schule"
	}
	return klassen
}

// klassenJeZweig: die Zweige in der Reihenfolge der Schule, je mit dem Anfang ihrer Klassennamen.
// Das Klassenfeld lässt auch „7 G“ zu und bei 5 und 6 den Jahrgang allein (validation.ts). Die
// Oberstufe heißt nach Jahrgang (12T1), Halbjahr (Q3) oder Tutorium (ET1).
var klassenJeZweig = []struct {
	zweig  string
	klasse *regexp.Regexp
}{
	{"unterstufe", regexp.MustCompile(`^0?[56](\D|$)`)},
	{"hauptschule", regexp.MustCompile(`(?i)^0?([7-9]|10)\s*h`)},
	{"realschule", regexp.MustCompile(`(?i)^0?([7-9]|10)\s*r`)},
	{"gymnasium", regexp.MustCompile(`(?i)^0?([7-9]|10)\s*g`)},
	{"oberstufe", regexp.MustCompile(`(?i)^(1[1-3](\D|$)|[eq]([1-4]|\b)|et\s?(\d|$))`)},
}

// ZweigeDerKlassen nennt die Zweige der Klassen („5a, 7G1“), jeden einmal, in der Reihenfolge der
// Klassen. Getrennt sind sie wie im Klassenfeld: Komma, &, + oder /.
func ZweigeDerKlassen(klassen string) []string {
	zweige := []string{}
	for _, klasse := range strings.FieldsFunc(klassen, func(r rune) bool { return strings.ContainsRune(",&+/", r) }) {
		for _, z := range klassenJeZweig {
			if z.klasse.MatchString(strings.TrimSpace(klasse)) && !slices.Contains(zweige, z.zweig) {
				zweige = append(zweige, z.zweig)
			}
		}
	}
	return zweige
}

// Innehat: Die Adresse gehört der Person oder der Vertretung der Abteilung.
func (d Department) Innehat(adresse string) bool {
	adresse = strings.TrimSpace(adresse)
	return adresse != "" && (strings.EqualFold(adresse, d.ManagerEmail) || strings.EqualFold(adresse, d.Vertretung))
}

// ZweigeDer gibt die Zweige, deren Termine p sieht, in der Reihenfolge der Schule: als Zweigleitung
// oder Vertretung die eigenen, als Schulleitung und als Stelle „Zweigleitung“ alle. alle heißt: auch
// Termine, deren Klasse zu keinem Zweig passt.
func ZweigeDer(p Person, abteilungen []Department) (zweige []Department, alle bool) {
	alle = IstSchulleitung(p.Rolle) || slices.ContainsFunc(abteilungen, func(d Department) bool {
		return d.ID == StelleZweigleitung && d.Innehat(p.Adresse)
	})
	zweige = []Department{}
	for _, z := range klassenJeZweig {
		for _, d := range abteilungen {
			if d.ID == z.zweig && d.Art == ArtZweig && (alle || d.Innehat(p.Adresse)) {
				zweige = append(zweige, d)
			}
		}
	}
	return zweige, alle
}

// Schultermin ist ein Antrag einer Kategorie mit Schulterminen, wie ihn die Zweigleitung sieht: was,
// wann, welche Klassen und wer verantwortlich ist, ohne Notizen, Adressen und Beteiligungen.
type Schultermin struct {
	ID          int        `json:"id"`
	Title       string     `json:"title"`
	Category    string     `json:"category"`
	Class       string     `json:"class"` // leer: die ganze Schule
	DueDate     time.Time  `json:"due_date"`
	Status      TaskStatus `json:"status"`
	TeacherCode string     `json:"teacher_code"`
	Begleitung  string     `json:"begleitung"`
	Zweige      []string   `json:"zweige"` // zu denen die Klassen gehören
}

// Betrifft: Der Termin gehört zu einem der Zweige oder zur ganzen Schule.
func (t Schultermin) Betrifft(zweige []Department) bool {
	return t.Class == "" || slices.ContainsFunc(zweige, func(d Department) bool { return slices.Contains(t.Zweige, d.ID) })
}
