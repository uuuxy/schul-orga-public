// formate.go – die Schultermine als iCalendar-Datei und als CSV für den Import in LANIS.
//
// Beide nennen, was im Schulkalender steht: Titel, Zeit, Ort, Klassen, Art und wer verantwortlich
// ist. Die Beschreibung des Antrags gehört nicht dazu: Sie richtet sich an die Schulleitung.
package kalender

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	icsZeit = "20060102T150405Z"
	icsTag  = "20060102"
)

// ics schreibt die Termine nach RFC 5545. Uhrzeiten stehen in Weltzeit, das versteht jeder
// Kalender ohne mitgelieferte Zeitzone; ganztägige Termine nennen nur den Tag, das Ende ist der
// Tag danach.
func ics(termine []termin, jetzt time.Time) []byte {
	var b strings.Builder
	zeile := func(teile ...string) { falten(&b, strings.Join(teile, "")) }
	zeile("BEGIN:VCALENDAR")
	zeile("VERSION:2.0")
	zeile("PRODID:-//Schul-Orga//DE")
	zeile("CALSCALE:GREGORIAN")
	zeile("METHOD:PUBLISH")
	zeile("X-WR-CALNAME:Schultermine")
	for _, t := range termine {
		zeile("BEGIN:VEVENT")
		zeile(fmt.Sprintf("UID:%d@school-calendar.local", t.antrag.ID))
		zeile("DTSTAMP:", jetzt.UTC().Format(icsZeit))
		if t.ganztaegig {
			zeile("DTSTART;VALUE=DATE:", t.von.Format(icsTag))
			zeile("DTEND;VALUE=DATE:", t.bis.AddDate(0, 0, 1).Format(icsTag))
		} else {
			zeile("DTSTART:", t.von.UTC().Format(icsZeit))
			zeile("DTEND:", t.bis.UTC().Format(icsZeit))
		}
		zeile("SUMMARY:", icsText(t.antrag.Title))
		zeile("DESCRIPTION:", icsText("Klasse/Gruppe: "+t.gruppe+"\nVerantwortlich: "+t.antrag.TeacherCode))
		if t.ort != "" {
			zeile("LOCATION:", icsText(t.ort))
		}
		zeile("STATUS:CONFIRMED")
		zeile("CATEGORIES:", icsText(t.antrag.Category))
		zeile("END:VEVENT")
	}
	zeile("END:VCALENDAR")
	return []byte(b.String())
}

// falten hängt die Zeile an und bricht sie nach höchstens 75 Bytes um, nie mitten im Zeichen; eine
// Fortsetzung beginnt mit einem Leerzeichen (RFC 5545, 3.1).
func falten(b *strings.Builder, zeile string) {
	platz := 75
	for len(zeile) > platz {
		ende := platz
		for !utf8.RuneStart(zeile[ende]) {
			ende--
		}
		b.WriteString(zeile[:ende] + "\r\n ")
		zeile, platz = zeile[ende:], 74
	}
	b.WriteString(zeile + "\r\n")
}

var icsZeichen = strings.NewReplacer("\\", "\\\\", ";", "\\;", ",", "\\,", "\n", "\\n", "\r", "")

func icsText(s string) string { return icsZeichen.Replace(s) }

// lanisCSV schreibt die Termine in den Spalten, die LANIS beim Import erwartet, mit BOM für Excel.
func lanisCSV(termine []termin) []byte {
	b := bytes.NewBufferString("\ufeff")
	w := csv.NewWriter(b)
	w.Comma = ';'
	zeilen := [][]string{{
		"Titel", "Art", "Von_Datum", "Von_Uhrzeit", "Bis_Datum", "Bis_Uhrzeit",
		"Beschreibung", "Ort", "Zielgruppe", "Verantwortlich",
	}}
	for _, t := range termine {
		von, bis := t.von.Format("15:04"), t.bis.Format("15:04")
		if t.ganztaegig {
			von, bis = "", ""
		}
		zeilen = append(zeilen, []string{
			csvFeld(t.antrag.Title), csvFeld(t.antrag.Category),
			t.von.Format("02.01.2006"), von, t.bis.Format("02.01.2006"), bis,
			"", csvFeld(t.ort), csvFeld(t.gruppe), csvFeld(t.antrag.TeacherCode),
		})
	}
	_ = w.WriteAll(zeilen) // in den Speicher schreibt es ohne Fehler
	return b.Bytes()
}

// csvFeld verhindert, dass eine Tabellenkalkulation Eingaben als Formel ausführt.
func csvFeld(wert string) string {
	if wert != "" && strings.ContainsRune("=+-@\t\r", rune(wert[0])) {
		return "'" + wert
	}
	return wert
}
