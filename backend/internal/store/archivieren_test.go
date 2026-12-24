package store

import (
	"context"
	"slices"
	"testing"
	"time"

	"schul-orga/backend/internal/domain"
)

// antragMitStatus legt einen Antrag an und setzt Status und Termin direkt in der Datenbank.
func antragMitStatus(t *testing.T, s *Store, status domain.TaskStatus, termin time.Time) int {
	t.Helper()
	id, err := s.CreateTaskWithAttachments(context.Background(), domain.Task{
		Title: "Antrag " + string(status), RequestorEmail: "lehrkraft@schule.test", Class: "7a",
		TeacherCode: "LK", Category: "Sonstiges", Status: domain.StatusOpen, DueDate: &termin,
	}, nil, nil)
	if err != nil {
		t.Fatalf("Antrag anlegen: %v", err)
	}
	if _, err := s.db.Exec("UPDATE tasks SET status = $1 WHERE id = $2", status, id); err != nil {
		t.Fatalf("Status setzen: %v", err)
	}
	return id
}

func imArchiv(t *testing.T, s *Store, id int) bool {
	t.Helper()
	var archiviert bool
	if err := s.db.QueryRow("SELECT archived_at IS NOT NULL FROM tasks WHERE id = $1", id).Scan(&archiviert); err != nil {
		t.Fatalf("Archivstand lesen: %v", err)
	}
	return archiviert
}

func TestArchiveTask_NurEntschiedenes(t *testing.T) {
	s := NewTestStore(t)
	ctx := context.Background()
	for _, f := range []struct {
		status   domain.TaskStatus
		erwartet bool
	}{
		{domain.StatusOpen, false},
		{domain.StatusPendingApproval, false},
		{domain.StatusWithdrawn, false},
		{domain.StatusApproved, true},
		{domain.StatusRejected, true},
	} {
		id := antragMitStatus(t, s, f.status, time.Now())
		ok, err := s.ArchiveTask(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		if ok != f.erwartet || imArchiv(t, s, id) != f.erwartet {
			t.Errorf("%s: ArchiveTask meldet %v, im Archiv %v, erwartet %v", f.status, ok, imArchiv(t, s, id), f.erwartet)
		}
	}

	id := antragMitStatus(t, s, domain.StatusApproved, time.Now())
	if ok, err := s.ArchiveTask(ctx, id); err != nil || !ok {
		t.Fatalf("erstes Archivieren: %v, %v", ok, err)
	}
	if ok, _ := s.ArchiveTask(ctx, id); ok {
		t.Error("Archivieren eines archivierten Antrags meldet Erfolg")
	}
	if ok, _ := s.ArchiveTask(ctx, 987654); ok {
		t.Error("Archivieren eines unbekannten Antrags meldet Erfolg")
	}
}

func TestArchiveTasks_MeldetNurArchivierte(t *testing.T) {
	s := NewTestStore(t)
	offen := antragMitStatus(t, s, domain.StatusOpen, time.Now())
	abstimmung := antragMitStatus(t, s, domain.StatusPendingApproval, time.Now())
	genehmigt := antragMitStatus(t, s, domain.StatusApproved, time.Now())
	abgelehnt := antragMitStatus(t, s, domain.StatusRejected, time.Now())

	archiviert, err := s.ArchiveTasks(context.Background(), []int{offen, abstimmung, genehmigt, abgelehnt, 987654})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(archiviert)
	if erwartet := []int{genehmigt, abgelehnt}; !slices.Equal(archiviert, erwartet) {
		t.Errorf("archiviert %v, erwartet %v", archiviert, erwartet)
	}
	if imArchiv(t, s, offen) || imArchiv(t, s, abstimmung) {
		t.Error("ein offener Antrag oder einer in Abstimmung liegt im Archiv")
	}
}

func TestAutoArchiveOldTasks_NurEntschiedenesMitAltemTermin(t *testing.T) {
	s := NewTestStore(t)
	alt := time.Now().AddDate(0, 0, -60)
	genehmigtAlt := antragMitStatus(t, s, domain.StatusApproved, alt)
	abgelehntAlt := antragMitStatus(t, s, domain.StatusRejected, alt)
	genehmigtNeu := antragMitStatus(t, s, domain.StatusApproved, time.Now().AddDate(0, 0, -5))
	offenAlt := antragMitStatus(t, s, domain.StatusOpen, alt)

	anzahl, err := s.AutoArchiveOldTasks(context.Background(), 30)
	if err != nil {
		t.Fatal(err)
	}
	if anzahl != 2 || !imArchiv(t, s, genehmigtAlt) || !imArchiv(t, s, abgelehntAlt) {
		t.Errorf("%d archiviert, erwartet die beiden alten entschiedenen Anträge", anzahl)
	}
	if imArchiv(t, s, genehmigtNeu) || imArchiv(t, s, offenAlt) {
		t.Error("ein neuer oder ein offener Antrag liegt im Archiv")
	}
}
