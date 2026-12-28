package kalender

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"schul-orga/backend/internal/config"
	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/mail"
	"schul-orga/backend/internal/util"
)

func TestMain(m *testing.M) {
	util.SchulzeitEinstellen()
	m.Run()
}

func antrag(id int, datum, details string) domain.Task {
	tag, _ := time.Parse(time.DateOnly, datum)
	return domain.Task{
		ID: id, Title: "Tagesexkursion: Mathematikum, Gießen", Category: "Tagesexkursion", Class: "7G1",
		TeacherCode: "MUE", Description: "nur für die Schulleitung", Status: domain.StatusApproved, DueDate: &tag, Details: details,
	}
}

// Uhrzeiten sind die der Schule, im Winter eine und im Sommer zwei Stunden vor Weltzeit. Bis
// 24.12.2026 standen sie als Weltzeit in der Datei, der Termin im Kalender also zu spät.
func TestICS_Uhrzeiten(t *testing.T) {
	for datum, erwartet := range map[string][2]string{
		"2027-01-15": {"DTSTART:20270115T070000Z", "DTEND:20270115T123000Z"},
		"2027-06-15": {"DTSTART:20270615T060000Z", "DTEND:20270615T113000Z"},
	} {
		datei := string(ics([]termin{terminAus(antrag(7, datum, `{"start_time":"08:00","end_time":"13:30","destination":"Gießen"}`))}, time.Now()))
		for _, zeile := range append(erwartet[:], "UID:7@school-calendar.local", `SUMMARY:Tagesexkursion: Mathematikum\, Gießen`, "LOCATION:Gießen") {
			if !strings.Contains(datei, zeile+"\r\n") {
				t.Errorf("%s: %q fehlt in\n%s", datum, zeile, datei)
			}
		}
		if strings.Contains(datei, "nur für die Schulleitung") {
			t.Error("Die Beschreibung gehört nicht in den Schulkalender.")
		}
	}
}

func TestICS_GanztaegigUndUmbruch(t *testing.T) {
	a := antrag(8, "2026-12-31", `{"single_hour":"3","room":"B202"}`)
	a.Title = strings.Repeat("ä", 60)
	datei := string(ics([]termin{terminAus(a)}, time.Now()))
	for _, zeile := range []string{"DTSTART;VALUE=DATE:20261231", "DTEND;VALUE=DATE:20270101", "LOCATION:B202"} {
		if !strings.Contains(datei, zeile+"\r\n") {
			t.Errorf("%q fehlt in\n%s", zeile, datei)
		}
	}
	for zeile := range strings.SplitSeq(datei, "\r\n") {
		if len(zeile) > 75 {
			t.Errorf("Zeile mit %d Bytes: %q", len(zeile), zeile)
		}
	}
	if !strings.Contains(strings.ReplaceAll(datei, "\r\n ", ""), "SUMMARY:"+a.Title) {
		t.Errorf("Der umgebrochene Titel ergibt nicht mehr das Original:\n%s", datei)
	}
}

func TestLanisCSV(t *testing.T) {
	a := antrag(9, "2027-01-15", `{"time_start":"18:00","time_end":"20:00","location":"Aula"}`)
	a.Title, a.Class = "=SUMME(A1)", domain.KlasseGanzeSchule
	zeilen := strings.Split(string(lanisCSV([]termin{terminAus(a)})), "\n")
	erwartet := "'=SUMME(A1);Tagesexkursion;15.01.2027;18:00;15.01.2027;20:00;;Aula;alle;MUE"
	if zeilen[1] != erwartet {
		t.Errorf("Zeile:\n got %s\nwant %s", zeilen[1], erwartet)
	}
}

type attrappe struct {
	stelle   *domain.Department
	antraege []domain.Task
	gemerkt  []int
	mails    map[string]string
	anhaenge int
	fehler   error
	nurFuer  string // der Fehler gilt nur dieser Adresse
}

func (a *attrappe) GetDepartmentByID(context.Context, string) (*domain.Department, error) {
	return a.stelle, nil
}
func (a *attrappe) SchultermineFuerExport(context.Context) ([]domain.Task, error) {
	return a.antraege, nil
}
func (a *attrappe) MerkeExport(_ context.Context, ids []int) error {
	a.gemerkt = ids
	return nil
}
func (a *attrappe) Verschicken(m domain.Mail, anhaenge ...mail.Anhang) error {
	if a.mails == nil {
		a.mails = map[string]string{}
	}
	if a.fehler != nil && (a.nurFuer == "" || a.nurFuer == m.An) {
		return a.fehler
	}
	a.mails[m.An], a.anhaenge = m.Text, len(anhaenge)
	return nil
}

// Die Mail geht an Person und Vertretung der Stelle; gemerkt wird erst, was hinaus ist.
func TestVerschicken(t *testing.T) {
	abgesagt := antrag(2, "2027-02-01", "")
	abgesagt.Status, abgesagt.Title = domain.StatusRejected, "Konzert"
	stelle := &domain.Department{ManagerEmail: "kalender@schule.test", Vertretung: "vertretung@schule.test"}
	a := &attrappe{stelle: stelle, antraege: []domain.Task{antrag(1, "2027-01-15", ""), abgesagt}}
	if err := NeuerExport(a, a, config.FeaturesConfig{}).verschicken(context.Background()); err != nil {
		t.Fatal(err)
	}
	mail := a.mails["vertretung@schule.test"]
	if len(a.mails) != 2 || a.anhaenge != 2 || !strings.Contains(mail, "neu genehmigt:\n\n- 15.01.2027: Tagesexkursion") ||
		!strings.Contains(mail, "löschen Sie sie im Schulkalender:\n\n- 01.02.2027: Konzert (Klasse 7G1)") {
		t.Errorf("Mails: %v", a.mails)
	}
	if !slices.Equal(a.gemerkt, []int{1, 2}) {
		t.Errorf("gemerkt: %v", a.gemerkt)
	}

	a = &attrappe{stelle: stelle, antraege: []domain.Task{antrag(1, "2027-01-15", "")}, fehler: errors.New("Postfach voll")}
	if err := NeuerExport(a, a, config.FeaturesConfig{}).verschicken(context.Background()); err == nil || a.gemerkt != nil {
		t.Errorf("nach einem Fehler gemerkt: %v (%v)", a.gemerkt, err)
	}
	a.nurFuer = "vertretung@schule.test"
	if err := NeuerExport(a, a, config.FeaturesConfig{}).verschicken(context.Background()); err != nil || len(a.mails) != 1 || !slices.Equal(a.gemerkt, []int{1}) {
		t.Errorf("die Person hat die Mail, die Vertretung nicht: %v, gemerkt %v (%v)", a.mails, a.gemerkt, err)
	}
	a = &attrappe{stelle: &domain.Department{}, antraege: []domain.Task{antrag(1, "2027-01-15", "")}}
	if err := NeuerExport(a, a, config.FeaturesConfig{}).verschicken(context.Background()); err == nil || len(a.mails) != 0 {
		t.Errorf("ohne Person verschickt: %v (%v)", a.mails, err)
	}
	a = &attrappe{stelle: stelle}
	if err := NeuerExport(a, a, config.FeaturesConfig{}).verschicken(context.Background()); err != nil || len(a.mails) != 0 {
		t.Errorf("ohne Neues verschickt: %v (%v)", a.mails, err)
	}
}

// Antwortet der Mailserver am Montag um sieben nicht, wartet der Export keine Woche.
func TestLauf(t *testing.T) {
	jetzt := time.Now()
	a := &attrappe{stelle: &domain.Department{ManagerEmail: "kalender@schule.test"}, antraege: []domain.Task{antrag(1, "2027-01-15", "")}, fehler: errors.New("aus")}
	e := NeuerExport(a, a, config.FeaturesConfig{CalendarExportDay: jetzt.Weekday().String(), CalendarExportTime: jetzt.Format("15:04")})
	if wieder := e.lauf(context.Background(), jetzt); !wieder.Equal(jetzt.Add(time.Hour)) {
		t.Errorf("nach einem Fehler geht es weiter um %s", wieder)
	}
	a.fehler = nil
	if wieder := e.lauf(context.Background(), jetzt); wieder.Sub(jetzt) < 6*24*time.Hour || len(a.mails) != 1 {
		t.Errorf("nach dem Versand geht es weiter um %s, Mails %v", wieder, a.mails)
	}
}

func TestNaechsterLauf(t *testing.T) {
	zeit := func(s string) time.Time {
		z, err := time.ParseInLocation("2006-01-02 15:04", s, time.Local)
		if err != nil {
			t.Fatal(err)
		}
		return z
	}
	for _, f := range []struct{ jetzt, tag, uhrzeit, erwartet string }{
		{"2026-12-24 02:00", "Monday", "07:00", "2026-12-28 07:00"},
		{"2026-12-28 06:59", "Monday", "07:00", "2026-12-28 07:00"},
		{"2026-12-28 07:00", "Monday", "07:00", "2027-01-04 07:00"},
		{"2026-12-24 02:00", "Thursday", "12:30", "2026-12-24 12:30"},
		{"2026-12-24 02:00", "Montag", "sieben", "2026-12-28 07:00"},
		{"2027-03-26 08:00", "Monday", "07:00", "2027-03-29 07:00"}, // über die Zeitumstellung
	} {
		if got := naechsterLauf(zeit(f.jetzt), f.tag, f.uhrzeit); !got.Equal(zeit(f.erwartet)) {
			t.Errorf("%+v: %s", f, got)
		}
	}
}
