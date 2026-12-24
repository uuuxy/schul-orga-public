package tasks

// Was der Server an einem Antrag prüft, falls ein Programm das Formular umgeht.

import (
	"strings"
	"testing"
	"time"

	"schul-orga/backend/internal/domain"
)

func amTag(jahr int, monat time.Month, tag int) *time.Time {
	t := time.Date(jahr, monat, tag, 0, 0, 0, 0, time.UTC)
	return &t
}

func TestAngabenPruefen(t *testing.T) {
	bald := time.Now().AddDate(0, 0, 60)
	gueltig := domain.Task{Title: "Titel", Category: "Sonstiges", Class: "7G", TeacherCode: "mue", DueDate: &bald}
	mit := func(aendern func(*domain.Task)) domain.Task {
		t := gueltig
		aendern(&t)
		return t
	}
	faelle := []struct {
		name   string
		antrag domain.Task
		fehler string // leer: in Ordnung
	}{
		{"vollständig", gueltig, ""},
		{"ohne Titel", mit(func(a *domain.Task) { a.Title = "  " }), "Titel fehlt"},
		{"Titel genau so lang wie erlaubt, mit Umlauten", mit(func(a *domain.Task) { a.Title = strings.Repeat("ü", maxTitel) }), ""},
		{"Titel zu lang", mit(func(a *domain.Task) { a.Title = strings.Repeat("ü", maxTitel+1) }), "Titel ist zu lang"},
		{"Beschreibung zu lang", mit(func(a *domain.Task) { a.Description = strings.Repeat("x", maxBeschreibung+1) }), "Beschreibung"},
		{"ohne Klasse", mit(func(a *domain.Task) { a.Class = "" }), "Klasse fehlt"},
		{"Mitteilung an die Planung ohne Klasse", mit(func(a *domain.Task) { a.Class, a.Category = "", domain.ArtMitteilung }), ""},
		{"ohne Datum", mit(func(a *domain.Task) { a.DueDate = nil }), "Datum fehlt"},
		{"Kosten leer", mit(func(a *domain.Task) { a.Details = `{"cost":""}` }), ""},
		{"Kosten mit Komma", mit(func(a *domain.Task) { a.Details = `{"cost":"12,50"}` }), ""},
		{"Kosten als Wort", mit(func(a *domain.Task) { a.Details = `{"cost":"viel"}` }), "eine Zahl sein"},
		{"Kosten negativ", mit(func(a *domain.Task) { a.Details = `{"cost":"-5"}` }), "negativ"},
		{"nur ein Beginn", mit(func(a *domain.Task) { a.Details = `{"start_time":"08:00","end_time":""}` }), "beide Uhrzeiten"},
		{"Lesenacht", mit(func(a *domain.Task) { a.Details = `{"time_start":"18:00","time_end":"08:00"}` }), ""},
		{"keine Uhrzeit", mit(func(a *domain.Task) { a.Details = `{"time_start":"früh","time_end":"08:00"}` }), "Uhrzeit ist ungültig"},
		{"unlesbare Angaben", mit(func(a *domain.Task) { a.Details = `{kaputt` }), "nicht lesen"},
	}
	for _, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			err := angabenPruefen(&f.antrag, nil)
			if (err == nil) != (f.fehler == "") || err != nil && !strings.Contains(err.Error(), f.fehler) {
				t.Errorf("Fehler %v, erwartet %q", err, f.fehler)
			}
		})
	}
}

// Bis zum 24.12.2026 stand „Kunst &amp; Musik“ in Liste, Mail und Druck.
func TestAngabenPruefen_SpeichertText(t *testing.T) {
	bald := time.Now().AddDate(0, 0, 60)
	a := domain.Task{
		Title: ` Kunst & Musik: "O'Neill" <script>alert(1)</script>`, Description: "2 < 3", Class: "07G,7R",
		Category: "Sonstiges", DueDate: &bald, Details: `{"room":"<b>Aula</b> & Foyer","resources":{"other":"Tisch & Stuhl"}}`,
	}
	if err := angabenPruefen(&a, nil); err != nil {
		t.Fatal(err)
	}
	if a.Title != `Kunst & Musik: "O'Neill"` || a.Description != "2 < 3" || a.Class != "7G, 7R" {
		t.Errorf("%q, %q, %q", a.Title, a.Description, a.Class)
	}
	if !gleicheAngaben(a.Details, `{"room":"Aula & Foyer","resources":{"other":"Tisch & Stuhl"}}`) {
		t.Errorf("Angaben: %s", a.Details)
	}
}

func TestVorlaufPruefen(t *testing.T) {
	mittwochAbend := time.Date(2026, time.November, 4, 22, 30, 0, 0, time.Local)
	for _, f := range []struct {
		termin *time.Time
		geht   bool
	}{
		{amTag(2026, time.November, 6), false}, // Freitag, der zweite Unterrichtstag
		{amTag(2026, time.November, 8), false}, // Sonntag zählt nicht
		{amTag(2026, time.November, 9), true},  // Montag, der dritte
	} {
		if err := vorlaufPruefen(*f.termin, mittwochAbend); (err == nil) != f.geht {
			t.Errorf("%s: %v", f.termin.Format("Mon 02.01."), err)
		}
	}
	err := vorlaufPruefen(*amTag(2026, time.November, 6), mittwochAbend)
	if err == nil || !strings.Contains(err.Error(), "frühestens geht der 09.11.2026") {
		t.Errorf("Die Meldung nennt den frühesten Tag nicht: %v", err)
	}
}

// Kurz vor dem Besuch lässt sich noch der Raum ändern, nur kein neuer Termin mehr ohne Vorlauf wählen.
func TestAngabenPruefen_VorlaufNurFuerEinenNeuenTermin(t *testing.T) {
	jetzt := time.Now()
	morgen := time.Date(jetzt.Year(), jetzt.Month(), jetzt.Day()+1, 0, 0, 0, 0, time.UTC)
	besuch := domain.Task{Title: "Unterrichtsbesuch", Category: domain.ArtUnterrichtsbesuch, Class: "7G", TeacherCode: "MUE", DueDate: &morgen}
	if err := angabenPruefen(&besuch, &morgen); err != nil {
		t.Errorf("Termin bleibt: %v", err)
	}
	if err := angabenPruefen(&besuch, nil); err == nil {
		t.Error("neuer Besuch für morgen angenommen")
	}
	frueher := morgen.AddDate(0, 1, 0)
	if err := angabenPruefen(&besuch, &frueher); err == nil {
		t.Error("auf morgen vorverlegt")
	}
}
