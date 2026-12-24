package store

import (
	"context"
	"database/sql"
	"errors"
	"sync"
	"testing"
	"time"

	"schul-orga/backend/internal/domain"
)

// Ein Antrag entsteht in einem Zug: mit Anhängen, Tracking-Link und ohne Stellen „Zur
// Entscheidung“. Die Stellen prüft beteiligung_test.go.
func TestCreateTaskWithAttachments(t *testing.T) {
	s := NewTestStore(t)
	ctx := context.Background()
	anhang := hochladen(t, s, "plan.pdf", "lehrkraft@schule.test")
	termin := time.Now().AddDate(0, 0, 14)
	id, err := s.CreateTaskWithAttachments(ctx, domain.Task{
		Title: "Projekttag", Class: "10a", TeacherCode: "LK", Category: "Sonstiges",
		RequestorEmail: "lehrkraft@schule.test", Status: domain.StatusOpen, DueDate: &termin,
		TrackingToken: "track123", ScheduleMatched: true, ComplianceVerified: true,
	}, []int{anhang}, nil)
	if err != nil {
		t.Fatal(err)
	}

	antrag, err := s.GetTaskByTrackingToken(ctx, "track123")
	if err != nil {
		t.Fatalf("Tracking-Link: %v", err)
	}
	if antrag.ID != id || antrag.Status != domain.StatusOpen || !antrag.ScheduleMatched || !antrag.ComplianceVerified {
		t.Errorf("angelegt: id %d, status %s, Bestätigungen %v/%v", antrag.ID, antrag.Status, antrag.ScheduleMatched, antrag.ComplianceVerified)
	}
	if len(antrag.Attachments) != 1 || antrag.Attachments[0].ID != anhang {
		t.Errorf("Anhänge: %+v", antrag.Attachments)
	}
	if len(antrag.Approvals) != 0 || antrag.PendingApprovals != 0 {
		t.Errorf("ohne Stellen angelegt, Beteiligungen: %+v", antrag.Approvals)
	}

	// Nach 90 Tagen gilt der Link nicht mehr: wie einer, den es nicht gibt.
	for tage, erwartet := range map[int]error{89: nil, 91: sql.ErrNoRows} {
		if _, err := s.db.Exec("UPDATE tasks SET created_at = NOW() - $1 * INTERVAL '1 day' WHERE id = $2", tage, id); err != nil {
			t.Fatal(err)
		}
		if _, err := s.GetTaskByTrackingToken(ctx, "track123"); !errors.Is(err, erwartet) {
			t.Errorf("Link nach %d Tagen: %v, erwartet %v", tage, err, erwartet)
		}
	}
}

// Ging die Antwort unterwegs verloren, schickt das Formular denselben Antrag noch einmal: Es bleibt
// einer, mit seinem Anhang, auch wenn beide gleichzeitig ankommen.
func TestCreateTaskWithAttachments_ZweimalAngekommen(t *testing.T) {
	s := NewTestStore(t)
	ctx := context.Background()
	anhang := hochladen(t, s, "plan.pdf", "lehrkraft@schule.test")
	antrag := domain.Task{Title: "Projekttag", Class: "5a", TeacherCode: "LK", Category: "Sonstiges",
		RequestorEmail: "lehrkraft@schule.test", Status: domain.StatusOpen, Einreichung: "e-1"}

	var ids [3]int
	var neue int
	var wg sync.WaitGroup
	var mu sync.Mutex
	for i := range ids {
		wg.Go(func() {
			id, err := s.CreateTaskWithAttachments(ctx, antrag, []int{anhang}, nil)
			mu.Lock()
			defer mu.Unlock()
			if err == nil {
				neue++
			} else if !errors.Is(err, domain.ErrSchonEingereicht) {
				t.Error(err)
			}
			ids[i] = id
		})
	}
	wg.Wait()
	if neue != 1 || ids[0] == 0 || ids[0] != ids[1] || ids[1] != ids[2] {
		t.Errorf("%d neue Anträge, Nummern %v; erwartet einen", neue, ids)
	}
	if e, err := s.GetTaskByID(ctx, ids[0]); err != nil || len(e.Attachments) != 1 || len(e.Verlauf) != 1 {
		t.Errorf("gespeichert: %+v (%v)", e, err)
	}

	// Wer die Nummer einer anderen Person schickt, erfährt nichts über deren Antrag.
	antrag.RequestorEmail = "andere@schule.test"
	if id, err := s.CreateTaskWithAttachments(ctx, antrag, nil, nil); err == nil || errors.Is(err, domain.ErrSchonEingereicht) || id != 0 {
		t.Errorf("fremde Einreichung: %d, %v", id, err)
	}
}

func TestCreateTaskWithAttachments_FremderAnhang(t *testing.T) {
	s := NewTestStore(t)
	ctx := context.Background()
	fremd := hochladen(t, s, "attest.pdf", "andere@schule.test")
	_, err := s.CreateTaskWithAttachments(ctx, domain.Task{Title: "Projekttag", RequestorEmail: "lehrkraft@schule.test"}, []int{fremd}, nil)
	if !errors.Is(err, domain.ErrAnhangFehlt) {
		t.Errorf("Fehler %v, erwartet ErrAnhangFehlt", err)
	}
	var anzahl int
	if err := s.db.QueryRow("SELECT COUNT(*) FROM tasks").Scan(&anzahl); err != nil || anzahl != 0 {
		t.Errorf("%d Anträge trotz Fehler (%v)", anzahl, err)
	}
}
