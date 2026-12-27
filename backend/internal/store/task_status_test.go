package store

// Statuswechsel gegen die echte Datenbank. Ersetzt den früheren sqlmock-Test, der nur den
// SQL-Text nachprüfte; die Fälle von dort stehen hier mit, dazu der Schutz für Zurückgezogenes.

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"testing"
	"time"

	"schul-orga/backend/internal/domain"
)

func TestUpdateTasksStatus_LeereListe(t *testing.T) {
	s := NewTestStore(t)
	geaendert, _, err := s.UpdateTasksStatus(context.Background(), nil, domain.StatusApproved, "Grund", "")
	if err != nil || len(geaendert) != 0 {
		t.Errorf("leere Liste: %v, %v", geaendert, err)
	}
}

// Wiederöffnen leert die Entscheidung und lässt die Beteiligungen stehen.
func TestUpdateTasksStatus_WiederOeffnenRaeumtAuf(t *testing.T) {
	s := NewTestStore(t)
	ctx := context.Background()
	// Beteiligt wird vor der Entscheidung, danach genehmigt.
	id := antragMitStatus(t, s, domain.StatusOpen, time.Now())
	if err := s.CreateTaskApproval(ctx, domain.TaskApproval{TaskID: id, Role: "Hausmeister", Email: "hm@schule.test", Status: domain.StatusApproved, Token: "schluessel-1"}, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec("UPDATE tasks SET status = $2, decision_at = NOW() WHERE id = $1", id, domain.StatusApproved); err != nil {
		t.Fatal(err)
	}

	geaendert, _, err := s.UpdateTasksStatus(ctx, wieGesehen(t, s, id), domain.StatusOpen, "", "sl@schule.test")
	if err != nil || !slices.Equal(geaendert, []int{id}) {
		t.Fatalf("Wiederöffnen: %v, %v", geaendert, err)
	}

	var status string
	var entschieden bool
	var freigaben int
	if err := s.db.QueryRow("SELECT status, decision_at IS NOT NULL FROM tasks WHERE id = $1", id).Scan(&status, &entschieden); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRow("SELECT count(*) FROM task_approvals WHERE task_id = $1", id).Scan(&freigaben); err != nil {
		t.Fatal(err)
	}
	if status != string(domain.StatusOpen) || entschieden || freigaben != 1 {
		t.Errorf("nach Wiederöffnen: Status %s, entschieden %v, %d Freigaben", status, entschieden, freigaben)
	}
}

func TestUpdateTasksStatus_GenehmigungMitBegruendungImVerlauf(t *testing.T) {
	s := NewTestStore(t)
	ctx := context.Background()
	ids := []int{antragMitStatus(t, s, domain.StatusOpen, time.Now()), antragMitStatus(t, s, domain.StatusPendingApproval, time.Now())}

	geaendert, _, err := s.UpdateTasksStatus(ctx, wieGesehen(t, s, ids...), domain.StatusApproved, " passt so ", "sl@schule.test")
	if err != nil || !slices.Equal(geaendert, ids) {
		t.Fatalf("Genehmigen: %v, %v", geaendert, err)
	}
	for _, id := range ids {
		task, err := s.GetTaskByID(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		if task.Status != domain.StatusApproved || task.DecisionAt == nil || task.InternalNotes != "" {
			t.Errorf("Antrag %d: Status %s, Entscheidung %v, Notizen %q", id, task.Status, task.DecisionAt, task.InternalNotes)
		}
		if got := verlaufAls(task.Verlauf); got != "eingereicht (lehrkraft@schule.test) | genehmigt: passt so (sl@schule.test)" {
			t.Errorf("Antrag %d, Verlauf: %s", id, got)
		}
	}
}

func TestStatuswechsel_ZurueckgezogenBleibtZurueckgezogen(t *testing.T) {
	s := NewTestStore(t)
	ctx := context.Background()
	zurueck := antragMitStatus(t, s, domain.StatusWithdrawn, time.Now())
	offen := antragMitStatus(t, s, domain.StatusOpen, time.Now())

	for _, status := range []domain.TaskStatus{domain.StatusApproved, domain.StatusRejected, domain.StatusOpen} {
		if err := s.UpdateTaskStatus(ctx, zurueck, domain.StatusOpen, status, "", ""); !errors.Is(err, domain.ErrWithdrawn) {
			t.Errorf("%s: Fehler %v, erwartet ErrWithdrawn", status, err)
		}
	}
	geaendert, anders, err := s.UpdateTasksStatus(ctx, wieGesehen(t, s, zurueck, offen), domain.StatusApproved, "", "")
	if err != nil || !slices.Equal(geaendert, []int{offen}) || !slices.Equal(anders, []int{zurueck}) {
		t.Errorf("gesammelt geändert %v, anders %v (%v), erwartet nur den offenen Antrag %d", geaendert, anders, err, offen)
	}
	if task, err := s.GetTaskByID(ctx, zurueck); err != nil || task.Status != domain.StatusWithdrawn {
		t.Errorf("zurückgezogener Antrag steht danach auf %v (%v)", task.Status, err)
	}
}

// Wer entscheidet, sagt dazu, wie der Antrag dabei aussah. Hat inzwischen jemand anderes entschieden,
// bleibt es dabei. Ob noch eine Stelle antworten muss, ändert daran nichts.
func TestUpdateTaskStatus_InzwischenAnders(t *testing.T) {
	s := NewTestStore(t)
	const offen, wartet, ja, nein, zurueck = domain.StatusOpen, domain.StatusPendingApproval, domain.StatusApproved, domain.StatusRejected, domain.StatusWithdrawn
	for _, f := range []struct {
		name                 string
		gesehen, jetzt, ziel domain.TaskStatus
		erwartet             error
	}{
		{"offen gesehen, inzwischen genehmigt", offen, ja, nein, domain.ErrInzwischenAnders},
		{"wartend gesehen, inzwischen abgelehnt", wartet, nein, ja, domain.ErrInzwischenAnders},
		{"genehmigt gesehen, inzwischen wieder offen", ja, offen, nein, domain.ErrInzwischenAnders},
		{"abgelehnt gesehen, inzwischen genehmigt", nein, ja, offen, domain.ErrInzwischenAnders},
		{"wartend gesehen, die Stelle hat geantwortet", wartet, offen, ja, nil},
		{"offen gesehen, eine Stelle ist dazugekommen", offen, wartet, ja, nil},
		{"genehmigt gesehen, doch ablehnen", ja, ja, nein, nil},
		{"abgelehnt gesehen, wieder öffnen", nein, nein, offen, nil},
		{"zweimal geklickt", offen, ja, ja, domain.ErrUnveraendert},
		{"inzwischen zurückgezogen", offen, zurueck, ja, domain.ErrWithdrawn},
		{"ohne Angabe wie noch nicht entschieden", "", offen, ja, nil},
		{"ohne Angabe, aber entschieden", "", nein, ja, domain.ErrInzwischenAnders},
	} {
		id := antragMitStatus(t, s, f.jetzt, time.Now())
		if err := s.UpdateTaskStatus(context.Background(), id, f.gesehen, f.ziel, "", "sl@schule.test"); !errors.Is(err, f.erwartet) {
			t.Errorf("%s: %v, erwartet %v", f.name, err, f.erwartet)
		}
		danach := f.ziel
		if f.erwartet != nil {
			danach = f.jetzt
		}
		erwarteStand(t, s, id, danach, f.name)
	}
}

// Aus dem Archiv wieder geöffnet liegt der Antrag im Eingang. Bis zum 27.12.2026 blieb er archiviert und
// stand in keiner Liste mehr.
func TestUpdateTaskStatus_WiederOeffnenHoltAusDemArchiv(t *testing.T) {
	s, ctx := NewTestStore(t), context.Background()
	id := antragMitStatus(t, s, domain.StatusApproved, time.Now())
	if archiviert, err := s.ArchiveTask(ctx, id); err != nil || !archiviert {
		t.Fatalf("Archivieren: %v, %v", archiviert, err)
	}
	pruefe(t, s.UpdateTaskStatus(ctx, id, domain.StatusApproved, domain.StatusRejected, "", "sl@schule.test"))
	if !imArchiv(t, s, id) {
		t.Error("umentschieden liegt er nicht mehr im Archiv")
	}
	pruefe(t, s.UpdateTaskStatus(ctx, id, domain.StatusRejected, domain.StatusOpen, "", "sl@schule.test"))
	if imArchiv(t, s, id) {
		t.Error("wieder geöffnet liegt er noch im Archiv")
	}
}

func TestUpdateTaskStatus_UnbekannterAntrag(t *testing.T) {
	s := NewTestStore(t)
	err := s.UpdateTaskStatus(context.Background(), 987654, domain.StatusOpen, domain.StatusApproved, "", "")
	if !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("Fehler %v, erwartet sql.ErrNoRows", err)
	}
}

func TestUnarchiveTask_ZurueckgezogenBleibtImArchiv(t *testing.T) {
	s := NewTestStore(t)
	id := antragMitStatus(t, s, domain.StatusWithdrawn, time.Now())
	if _, err := s.db.Exec("UPDATE tasks SET archived_at = NOW() WHERE id = $1", id); err != nil {
		t.Fatal(err)
	}
	if err := s.UnarchiveTask(context.Background(), id); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("Fehler %v, erwartet sql.ErrNoRows", err)
	}
	if !imArchiv(t, s, id) {
		t.Error("zurückgezogener Antrag ist nicht mehr im Archiv")
	}
}
