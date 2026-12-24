package store

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"schul-orga/backend/internal/domain"
)

// Geändert wird über das Formular: alle Angaben, Termin, Bestätigungen und Anhänge. Wer den
// Antrag gestellt hat, seine Art und sein Stand bleiben, auch wenn die Eingabe anderes behauptet.
// Bis 14.11.2026 schrieb UpdateTask details auch, wenn sie leer mitkamen, und löschte damit
// Datum, Räume und Zeiten; der frühere sqlmock-Test prüfte nur den SQL-Text und sah das nicht.
func TestUpdateTask_AendertAlleAngaben(t *testing.T) {
	s := NewTestStore(t)
	ctx := context.Background()
	termin := time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC)
	behalten := hochladen(t, s, "plan.pdf", "lehrkraft@schule.test")
	entfernt := hochladen(t, s, "alt.pdf", "lehrkraft@schule.test")
	neu := hochladen(t, s, "neu.pdf", "lehrkraft@schule.test")
	id, err := s.CreateTaskWithAttachments(ctx, domain.Task{
		Title: "Raumänderung: B202", Description: "alt", Class: "7a", TeacherCode: "LK", Category: "Raumänderung",
		RequestorEmail: "lehrkraft@schule.test", Status: domain.StatusOpen, DueDate: &termin,
		Details: `{"room_old":"A101","room_new":"B202"}`,
	}, []int{behalten, entfernt}, nil)
	if err != nil {
		t.Fatal(err)
	}

	spaeter := termin.AddDate(0, 0, 7)
	err = s.UpdateTask(ctx, domain.Task{ID: id, Title: "Raumänderung: C303", Description: "neu", Class: "7b",
		DueDate: &spaeter, Details: `{"room_old":"A101","room_new":"C303"}`, ScheduleMatched: true,
		TeacherCode: "XX", Category: "Sonstiges", RequestorEmail: "fremd@schule.test", Status: domain.StatusApproved},
		[]int{behalten, neu}, domain.Stellenwechsel{}, domain.Ereignis{Wer: "lehrkraft@schule.test", Text: "Titel, Termin, Angaben, 1 neuer Anhang, 1 Anhang entfernt"})
	if err != nil {
		t.Fatal(err)
	}

	task, err := s.GetTaskByID(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if task.Title != "Raumänderung: C303" || task.Description != "neu" || task.Class != "7b" || !task.ScheduleMatched {
		t.Errorf("nicht geändert: %q, %q, %q, Stundenplan %v", task.Title, task.Description, task.Class, task.ScheduleMatched)
	}
	if !strings.Contains(task.Details, "C303") || task.DueDate == nil || !task.DueDate.Equal(spaeter) {
		t.Errorf("Angaben oder Termin nicht geändert: %q, %v", task.Details, task.DueDate)
	}
	if task.TeacherCode != "LK" || task.Category != "Raumänderung" || task.RequestorEmail != "lehrkraft@schule.test" || task.Status != domain.StatusOpen {
		t.Errorf("überschrieben: Kürzel %q, Art %q, Antragsteller %q, Stand %q", task.TeacherCode, task.Category, task.RequestorEmail, task.Status)
	}
	if got := anhangNamen(task.Attachments); got != "neu.pdf plan.pdf" {
		t.Errorf("Anhänge: %s, erwartet neu.pdf und plan.pdf", got)
	}
	var abgehaengt bool
	if err := s.db.QueryRow("SELECT task_id IS NULL FROM attachments WHERE id = $1", entfernt).Scan(&abgehaengt); err != nil || !abgehaengt {
		t.Errorf("entfernter Anhang hängt noch am Antrag (%v)", err)
	}
	if got := verlaufAls(task.Verlauf); got != "eingereicht (lehrkraft@schule.test) | geaendert: Titel, Termin, Angaben, 1 neuer Anhang, 1 Anhang entfernt (lehrkraft@schule.test)" {
		t.Errorf("Verlauf: %s", got)
	}
	if von := task.Verlauf[1].Von; von != domain.VonLehrkraft {
		t.Errorf("geändert von %q, erwartet die Lehrkraft", von)
	}

	// Speichern ohne Änderung schreibt nichts in den Verlauf.
	if err := s.UpdateTask(ctx, *task, []int{behalten, neu}, domain.Stellenwechsel{}, domain.Ereignis{Wer: "sl@schule.test"}); err != nil {
		t.Fatal(err)
	}
	if task, _ := s.GetTaskByID(ctx, id); len(task.Verlauf) != 2 {
		t.Errorf("Verlauf nach Speichern ohne Änderung: %s", verlaufAls(task.Verlauf))
	}
}

// hochladen: eine Datei, die noch zu keinem Antrag gehört.
func hochladen(t *testing.T, s *Store, name, von string) int {
	t.Helper()
	id, err := s.CreateAttachment(context.Background(), domain.Attachment{Filename: name, Path: "a/" + name, Von: von})
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// Anhängen lässt sich nur, was man selbst hochgeladen hat und was noch frei ist; sonst ändert sich
// nichts. Alle entfernen geht.
func TestUpdateTask_AnhaengeAnderer(t *testing.T) {
	s := NewTestStore(t)
	ctx := context.Background()
	id := antragMitStatus(t, s, domain.StatusOpen, time.Now())
	anderer := antragMitStatus(t, s, domain.StatusOpen, time.Now())
	speichern := func(id int, anhaenge ...int) error {
		task, _ := s.GetTaskByID(ctx, id)
		return s.UpdateTask(ctx, *task, anhaenge, domain.Stellenwechsel{}, domain.Ereignis{Wer: "lehrkraft@schule.test"})
	}
	mein, vergeben := hochladen(t, s, "mein.pdf", "lehrkraft@schule.test"), hochladen(t, s, "vergeben.pdf", "lehrkraft@schule.test")
	if err := errors.Join(speichern(id, mein), speichern(anderer, vergeben)); err != nil {
		t.Fatal(err)
	}

	for name, fremd := range map[string]int{
		"von jemand anderem": hochladen(t, s, "fremd.pdf", "andere@schule.test"), "schon vergeben": vergeben, "gibt es nicht": 99999,
	} {
		if err := speichern(id, fremd); !errors.Is(err, domain.ErrAnhangFehlt) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if e, _ := s.GetTaskByID(ctx, id); anhangNamen(e.Attachments) != "mein.pdf" {
		t.Errorf("Anhänge nach den abgelehnten Änderungen: %q", anhangNamen(e.Attachments))
	}
	if a, _ := s.GetTaskByID(ctx, anderer); anhangNamen(a.Attachments) != "vergeben.pdf" {
		t.Errorf("Anhang gewandert, dort bleibt %q", anhangNamen(a.Attachments))
	}
	if err := speichern(id); err != nil {
		t.Fatal(err)
	}
	if e, _ := s.GetTaskByID(ctx, id); len(e.Attachments) != 0 {
		t.Errorf("Anhänge nach dem Entfernen aller: %s", anhangNamen(e.Attachments))
	}
}

func TestUpdateTask_NurVorDerEntscheidung(t *testing.T) {
	s := NewTestStore(t)
	ctx := context.Background()
	aendern := func(id int) error {
		return s.UpdateTask(ctx, domain.Task{ID: id, Title: "neu", Class: "7a"}, nil, domain.Stellenwechsel{}, domain.Ereignis{Text: "Titel"})
	}
	for _, status := range []domain.TaskStatus{domain.StatusApproved, domain.StatusRejected, domain.StatusWithdrawn} {
		if err := aendern(antragMitStatus(t, s, status, time.Now())); !errors.Is(err, domain.ErrNotEditable) {
			t.Errorf("%s: Fehler %v, erwartet ErrNotEditable", status, err)
		}
	}
	// In Abstimmung ist noch nicht entschieden (domain.VorDerEntscheidung).
	if err := aendern(antragMitStatus(t, s, domain.StatusPendingApproval, time.Now())); err != nil {
		t.Errorf("in Abstimmung: Fehler %v, erwartet keinen", err)
	}
	imArchivOffen := antragMitStatus(t, s, domain.StatusOpen, time.Now())
	if _, err := s.db.Exec("UPDATE tasks SET archived_at = NOW() WHERE id = $1", imArchivOffen); err != nil {
		t.Fatal(err)
	}
	if err := aendern(imArchivOffen); !errors.Is(err, domain.ErrNotEditable) {
		t.Errorf("im Archiv: Fehler %v, erwartet ErrNotEditable", err)
	}
	if err := aendern(987654); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("unbekannt: Fehler %v, erwartet sql.ErrNoRows", err)
	}
}

// anhangNamen: die Dateinamen, sortiert und mit Leerzeichen getrennt.
func anhangNamen(anhaenge []domain.Attachment) string {
	namen := make([]string, 0, len(anhaenge))
	for _, a := range anhaenge {
		namen = append(namen, a.Filename)
	}
	slices.Sort(namen)
	return strings.Join(namen, " ")
}
