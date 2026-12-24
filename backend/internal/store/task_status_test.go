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
	geaendert, err := s.UpdateTasksStatus(context.Background(), []int{}, domain.StatusApproved, "Grund", "")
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

	geaendert, err := s.UpdateTasksStatus(ctx, []int{id}, domain.StatusOpen, "", "sl@schule.test")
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

	geaendert, err := s.UpdateTasksStatus(ctx, ids, domain.StatusApproved, " passt so ", "sl@schule.test")
	slices.Sort(geaendert)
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
		if err := s.UpdateTaskStatus(ctx, zurueck, status, "", ""); !errors.Is(err, domain.ErrWithdrawn) {
			t.Errorf("%s: Fehler %v, erwartet ErrWithdrawn", status, err)
		}
	}
	geaendert, err := s.UpdateTasksStatus(ctx, []int{zurueck, offen}, domain.StatusApproved, "", "")
	if err != nil || !slices.Equal(geaendert, []int{offen}) {
		t.Errorf("gesammelt geändert %v (%v), erwartet nur den offenen Antrag %d", geaendert, err, offen)
	}
	if task, err := s.GetTaskByID(ctx, zurueck); err != nil || task.Status != domain.StatusWithdrawn {
		t.Errorf("zurückgezogener Antrag steht danach auf %v (%v)", task.Status, err)
	}
}

func TestUpdateTaskStatus_UnbekannterAntrag(t *testing.T) {
	s := NewTestStore(t)
	err := s.UpdateTaskStatus(context.Background(), 987654, domain.StatusApproved, "", "")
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
