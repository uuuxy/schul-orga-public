// termin.go – aus einem genehmigten Antrag ein Kalendertermin.
//
// Welche Anträge Schultermine sind, stellt die Schulleitung je Kategorie ein (Einstellungen →
// Kategorien) und wählt die Abfrage aus (store.SchultermineFuerExport).
package kalender

import (
	"cmp"
	"encoding/json"
	"strings"
	"time"

	"schul-orga/backend/internal/domain"
)

// termin ist ein Schultermin, wie ihn beide Formate brauchen. Ohne Uhrzeiten ist er ganztägig,
// etwa eine Weihnachtsfeier „in der 3. Stunde“.
type termin struct {
	antrag     domain.Task
	von, bis   time.Time
	ganztaegig bool
	ort        string
	gruppe     string
}

// angaben: was die Formulare der Schultermine über Zeit und Ort sagen (Tagesexkursion,
// Veranstaltung, Weihnachtsfeier).
type angaben struct {
	StartTime     string `json:"start_time"`
	EndTime       string `json:"end_time"`
	TimeStart     string `json:"time_start"`
	TimeEnd       string `json:"time_end"`
	Destination   string `json:"destination"`
	Location      string `json:"location"`
	LocationOther string `json:"location_other"`
	Room          string `json:"room"`
}

// terminAus macht aus einem Antrag mit Datum einen Termin.
func terminAus(a domain.Task) termin {
	var d angaben
	_ = json.Unmarshal([]byte(a.Details), &d) // ohne Formularangaben bleibt es ein ganztägiger Termin
	tag := *a.DueDate
	t := termin{
		antrag: a, von: tag, bis: tag, ganztaegig: true, gruppe: gruppe(a.Class),
		ort: cmp.Or(d.LocationOther, d.Location, d.Destination, d.Room),
	}
	von, errVon := time.Parse("15:04", cmp.Or(d.StartTime, d.TimeStart))
	bis, errBis := time.Parse("15:04", cmp.Or(d.EndTime, d.TimeEnd))
	if errVon == nil && errBis == nil {
		t.von, t.bis, t.ganztaegig = um(tag, von), um(tag, bis), false
	}
	return t
}

// um: die Uhrzeit an diesem Tag, in der Zeitzone der Schule (util.Zeitzone).
func um(tag, uhr time.Time) time.Time {
	j, m, d := tag.Date()
	return time.Date(j, m, d, uhr.Hour(), uhr.Minute(), 0, 0, time.Local)
}

// gruppe nennt, wen der Termin betrifft, wie der Import von LANIS es erwartet.
func gruppe(klassen string) string {
	switch {
	case klassen == "" || klassen == domain.KlasseGanzeSchule:
		return "alle"
	case strings.Contains(strings.ToLower(klassen), "stufe"):
		return klassen
	}
	return "Klasse " + klassen
}
