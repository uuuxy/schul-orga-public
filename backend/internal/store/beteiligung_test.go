package store

// Die Stellen an einem Antrag, gegen die echte Datenbank: Der Stand folgt an einer Stelle aus
// den Beteiligungen, gleich in welcher Reihenfolge Stellen angefragt werden und antworten
// (docs/ERLEDIGT.md, Schritt 8).

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"schul-orga/backend/internal/domain"
)

// stelle: eine Beteiligung mit dem Link "link-<rolle>".
func stelle(rolle string, status domain.TaskStatus) domain.TaskApproval {
	return domain.TaskApproval{Role: rolle, Email: strings.ToLower(rolle) + "@schule.test", Status: status, Token: "link-" + rolle}
}

// antragMitStellen reicht einen Antrag mit diesen Stellen ein, wie CreateTask es tut.
func antragMitStellen(t *testing.T, s *Store, stellen ...domain.TaskApproval) int {
	t.Helper()
	id, err := s.CreateTaskWithAttachments(context.Background(), domain.Task{
		Title: "Tagesexkursion", Class: "5a", TeacherCode: "LK", Category: "Tagesexkursion",
		RequestorEmail: "lehrkraft@schule.test", Status: domain.StatusOpen,
	}, nil, stellen)
	if err != nil {
		t.Fatalf("Antrag einreichen: %v", err)
	}
	return id
}

func standVon(t *testing.T, s *Store, id int) domain.TaskStatus {
	t.Helper()
	var status domain.TaskStatus
	if err := s.db.QueryRow("SELECT status FROM tasks WHERE id = $1", id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	return status
}

// wieGesehen: die Anträge, wie sie gerade dastehen, für eine Entscheidung über mehrere.
func wieGesehen(t *testing.T, s *Store, ids ...int) map[int]domain.TaskStatus {
	t.Helper()
	gesehen := map[int]domain.TaskStatus{}
	for _, id := range ids {
		gesehen[id] = standVon(t, s, id)
	}
	return gesehen
}

func erwarteStand(t *testing.T, s *Store, id int, erwartet domain.TaskStatus, wann string) {
	t.Helper()
	if got := standVon(t, s, id); got != erwartet {
		t.Errorf("%s: Stand %s, erwartet %s", wann, got, erwartet)
	}
}

// antwortZumLink antwortet wie die Seite hinter dem Link aus der Mail.
func antwortZumLink(s *Store, ctx context.Context, link string, status domain.TaskStatus, kommentar string) error {
	b, err := s.GetApprovalByToken(ctx, link)
	if err != nil {
		return err
	}
	return s.AntwortZurBeteiligung(ctx, b.ID, status, kommentar, "")
}

func antworten(t *testing.T, s *Store, rolle string, status domain.TaskStatus) {
	t.Helper()
	if err := antwortZumLink(s, context.Background(), "link-"+rolle, status, ""); err != nil {
		t.Fatalf("Antwort %s: %v", rolle, err)
	}
}

func TestBeteiligung_ZweigleitungWieJedeStelle(t *testing.T) {
	s := NewTestStore(t)
	id := antragMitStellen(t, s, stelle("Zweigleitung", domain.StatusPendingApproval))
	erwarteStand(t, s, id, domain.StatusPendingApproval, "eingereicht")

	a, err := s.GetApprovalByToken(context.Background(), "link-Zweigleitung")
	if err != nil || a.TaskID != id || a.Role != "Zweigleitung" {
		t.Fatalf("Link der Zweigleitung: %+v, %v", a, err)
	}
	antrag, err := s.GetTaskByID(context.Background(), id)
	if err != nil || antrag.PendingApprovals != 1 || len(antrag.Approvals) != 1 {
		t.Fatalf("Antrag: %+v, %v", antrag, err)
	}
}

// Vorher sprang der Antrag nach der ersten Antwort auf „Zur Entscheidung“, und der Link der
// Zweigleitung galt nicht mehr (Befunde vom 9.11.2026).
func TestBeteiligung_ReihenfolgeIstEgal(t *testing.T) {
	for _, reihenfolge := range [][]string{{"Zweigleitung", "Hausmeister"}, {"Hausmeister", "Zweigleitung"}} {
		t.Run(strings.Join(reihenfolge, " vor "), func(t *testing.T) {
			s := NewTestStore(t)
			id := antragMitStellen(t, s,
				stelle("Zweigleitung", domain.StatusPendingApproval), stelle("Hausmeister", domain.StatusPendingApproval))

			antworten(t, s, reihenfolge[0], domain.StatusApproved)
			erwarteStand(t, s, id, domain.StatusPendingApproval, "nach der ersten Antwort")
			antworten(t, s, reihenfolge[1], domain.StatusApproved)
			erwarteStand(t, s, id, domain.StatusOpen, "nach beiden Antworten")

			antrag, err := s.GetTaskByID(context.Background(), id)
			if err != nil || antrag.DecisionAt != nil || antrag.PendingApprovals != 0 {
				t.Errorf("entschieden hat noch niemand: %+v, %v", antrag, err)
			}
		})
	}
}

// Ein Einwand hält nichts auf und lehnt nichts ab; er steht an der Stelle, nicht im
// Ablehnungsgrund (den las die Lehrkraft als „Grund für Ablehnung“).
func TestBeteiligung_EinwandGehtZurEntscheidung(t *testing.T) {
	s := NewTestStore(t)
	ctx := context.Background()
	id := antragMitStellen(t, s,
		stelle("Zweigleitung", domain.StatusPendingApproval), stelle("Hausmeister", domain.StatusPendingApproval))

	if err := antwortZumLink(s, ctx, "link-Zweigleitung", domain.StatusRejected, "Klassenarbeit an dem Tag"); err != nil {
		t.Fatal(err)
	}
	erwarteStand(t, s, id, domain.StatusPendingApproval, "Einwand, Hausmeister fehlt")
	antworten(t, s, "Hausmeister", domain.StatusApproved)
	erwarteStand(t, s, id, domain.StatusOpen, "alle haben geantwortet")

	antrag, err := s.GetTaskByID(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if antrag.RejectionReason != "" {
		t.Errorf("Ablehnungsgrund %q, abgelehnt hat niemand", antrag.RejectionReason)
	}
	z := antrag.Approvals[0]
	if z.Role != "Zweigleitung" || z.Status != domain.StatusRejected || z.Comment != "Klassenarbeit an dem Tag" || z.ResolvedAt == nil {
		t.Errorf("Einwand der Zweigleitung: %+v", z)
	}
}

// Wer nur zur Kenntnis bekommt, hält nichts auf und kann über den Link nicht antworten.
func TestBeteiligung_StellenDazuUndWeg(t *testing.T) {
	s := NewTestStore(t)
	ctx := context.Background()
	id := antragMitStellen(t, s)
	erwarteStand(t, s, id, domain.StatusOpen, "ohne Stellen")

	presse := stelle("Presse", domain.StatusNotified)
	presse.TaskID = id
	if err := s.CreateTaskApproval(ctx, presse, "sl@schule.test"); err != nil {
		t.Fatal(err)
	}
	erwarteStand(t, s, id, domain.StatusOpen, "Presse zur Kenntnis")
	if err := antwortZumLink(s, ctx, "link-Presse", domain.StatusApproved, ""); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("Antwort zur Kenntnis: %v, erwartet sql.ErrNoRows", err)
	}

	hausmeister := stelle("Hausmeister", domain.StatusPendingApproval)
	hausmeister.TaskID = id
	if err := s.CreateTaskApproval(ctx, hausmeister, "sl@schule.test"); err != nil {
		t.Fatal(err)
	}
	erwarteStand(t, s, id, domain.StatusPendingApproval, "Hausmeister dazu")
	if err := s.DeleteTaskApproval(ctx, id, "Hausmeister", "sl@schule.test"); err != nil {
		t.Fatal(err)
	}
	erwarteStand(t, s, id, domain.StatusOpen, "Hausmeister wieder weg")
}

// Vorher konnten Stellen nach der Entscheidung noch antworten, der Verlauf zeigte die Antwort
// dann vor der Entscheidung.
func TestBeteiligung_AntwortNurVorDerEntscheidung(t *testing.T) {
	s := NewTestStore(t)
	ctx := context.Background()
	id := antragMitStellen(t, s, stelle("Zweigleitung", domain.StatusPendingApproval))
	if err := s.UpdateTaskStatus(ctx, id, domain.StatusOpen, domain.StatusApproved, "", "sl@schule.test"); err != nil {
		t.Fatal(err)
	}
	if err := antwortZumLink(s, ctx, "link-Zweigleitung", domain.StatusApproved, ""); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("Antwort nach der Entscheidung: %v, erwartet sql.ErrNoRows", err)
	}
	erwarteStand(t, s, id, domain.StatusApproved, "nach der späten Antwort")
	spaet := stelle("Hausmeister", domain.StatusPendingApproval)
	spaet.TaskID = id
	if err := s.CreateTaskApproval(ctx, spaet, "sl@schule.test"); !errors.Is(err, domain.ErrNotEditable) {
		t.Errorf("Stelle nach der Entscheidung beteiligt: %v, erwartet domain.ErrNotEditable", err)
	}

	zurueck := antragMitStellen(t, s, stelle("Technik", domain.StatusPendingApproval))
	pruefe(t, s.UpdateTaskStatus(ctx, zurueck, domain.StatusOpen, domain.StatusWithdrawn, "", "lehrkraft@schule.test"))
	if err := antwortZumLink(s, ctx, "link-Technik", domain.StatusApproved, ""); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("Antwort nach dem Zurückziehen: %v, erwartet sql.ErrNoRows", err)
	}
}

func TestBeteiligung_LinkGiltEinmal(t *testing.T) {
	s := NewTestStore(t)
	id := antragMitStellen(t, s, stelle("Zweigleitung", domain.StatusPendingApproval))

	var erfolge atomic.Int64
	var wg sync.WaitGroup
	start := make(chan struct{})
	for range 10 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			if antwortZumLink(s, context.Background(), "link-Zweigleitung", domain.StatusApproved, "") == nil {
				erfolge.Add(1)
			}
		}()
	}
	close(start)
	wg.Wait()

	if erfolge.Load() != 1 {
		t.Errorf("%d von 10 gleichzeitigen Antworten angenommen, erwartet genau eine", erfolge.Load())
	}
	erwarteStand(t, s, id, domain.StatusOpen, "nach der Antwort")
}

func TestBeteiligung_WiederOeffnenLeitetStandAb(t *testing.T) {
	s := NewTestStore(t)
	ctx := context.Background()
	id := antragMitStellen(t, s, stelle("Zweigleitung", domain.StatusPendingApproval))
	if err := s.UpdateTaskStatus(ctx, id, domain.StatusOpen, domain.StatusApproved, "", "sl@schule.test"); err != nil {
		t.Fatal(err)
	}
	if err := s.UpdateTaskStatus(ctx, id, domain.StatusApproved, domain.StatusOpen, "", "sl@schule.test"); err != nil {
		t.Fatal(err)
	}
	// Wiederöffnen lässt die Beteiligungen stehen: Die Zweigleitung hat noch nicht geantwortet.
	erwarteStand(t, s, id, domain.StatusPendingApproval, "wieder geöffnet")
	antworten(t, s, "Zweigleitung", domain.StatusApproved)
	erwarteStand(t, s, id, domain.StatusOpen, "nach der Antwort")
}
