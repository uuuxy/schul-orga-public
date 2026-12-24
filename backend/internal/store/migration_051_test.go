package store

// Die Migration 051 zieht die Zweigleitung nach task_approvals um. Die Altdaten bilden nach,
// was am 14.11.2026 auf dem Testserver lag: ein offener Link, Links an längst entschiedenen
// Anträgen, doppelte Vermerke einer Ablehnung, leere Hashes, Vermerke anderer Stellen.

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/pressly/goose/v3"

	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/util"
)

type altAntrag struct {
	status, notizen, hash, grund string
	ablauf                       *time.Time
}

// altAnlegen schreibt einen Antrag im Schema von Migration 050.
func altAnlegen(t *testing.T, db *sql.DB, erstellt time.Time, a altAntrag) int {
	t.Helper()
	var id int
	err := db.QueryRow(`
		INSERT INTO tasks (title, requestor_email, status, category, class, created_at,
		                   internal_notes, approval_token_hash, approval_token_expires, rejection_reason)
		VALUES ('Alt', 'lk@schule.test', $1, 'Tagesexkursion', '5a', $2, $3, $4, $5, NULLIF($6, ''))
		RETURNING id`, a.status, erstellt, a.notizen, a.hash, a.ablauf, a.grund).Scan(&id)
	if err != nil {
		t.Fatalf("Altantrag: %v", err)
	}
	return id
}

func altStelle(t *testing.T, db *sql.DB, taskID int, rolle string, status domain.TaskStatus) {
	t.Helper()
	if _, err := db.Exec(`INSERT INTO task_approvals (task_id, role, email, status, created_at)
		VALUES ($1, $2, '', $3, NOW())`, taskID, rolle, status); err != nil {
		t.Fatal(err)
	}
}

// zweigleitungVon: die Zeilen der Zweigleitung als „Status: Kommentar“, mit SQL statt des heutigen
// Stores, der das Schema späterer Migrationen erwartet.
func zweigleitungVon(t *testing.T, s *Store, id int) []string {
	t.Helper()
	rows, err := s.db.Query(`SELECT status || ': ' || COALESCE(comment, '') FROM task_approvals
		WHERE task_id = $1 AND role = 'Zweigleitung' ORDER BY id`, id)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var zeilen []string
	for rows.Next() {
		var z string
		if err := rows.Scan(&z); err != nil {
			t.Fatal(err)
		}
		zeilen = append(zeilen, z)
	}
	return zeilen
}

func TestMigration051_ZweigleitungZiehtUm(t *testing.T) {
	s := NewTestStore(t)
	ctx := context.Background()
	if err := goose.DownTo(s.db, "migrations_pg", 50); err != nil {
		t.Fatalf("zurück auf 050: %v", err)
	}

	vorZweiTagen := time.Now().Add(-48 * time.Hour)
	morgen := time.Now().Add(24 * time.Hour)
	imMai := time.Date(2026, 5, 6, 9, 0, 0, 0, time.UTC)
	offen := altAnlegen(t, s.db, vorZweiTagen, altAntrag{status: "PendingApproval", hash: util.HashToken("alter-link"), ablauf: &morgen})
	verwaist := altAnlegen(t, s.db, vorZweiTagen, altAntrag{status: "Open", hash: util.HashToken("verwaister-link")})
	entschieden := altAnlegen(t, s.db, imMai, altAntrag{status: "Rejected", hash: util.HashToken("toter-link"), grund: "zu teuer"})
	doppelt := altAnlegen(t, s.db, imMai, altAntrag{status: "Rejected", notizen: "[06.05. 10:00] ⚠️ Zweigleitung hat abgelehnt: zu heiß\n[06.05. 10:00] Abgelehnt (Magic Link): zu heiß"})
	zugestimmt := altAnlegen(t, s.db, imMai, altAntrag{status: "Approved", notizen: "[18.05. 09:00] Genehmigt (Magic Link): passt"})
	andere := altAnlegen(t, s.db, imMai, altAntrag{status: "Open", grund: "Technik: Beamer kaputt",
		notizen: "[01.05. 08:00] Technik hat abgelehnt (Magic Link): Beamer kaputt\n[02.05. 09:00] Genehmigt (Dashboard): ok\n[03.05. 09:00] Zweigleitung hat abgelehnt (Magic Link): von Hand angefragt"})
	altStelle(t, s.db, andere, "Technik", domain.StatusRejected)
	ohneLink := altAnlegen(t, s.db, imMai, altAntrag{status: "PendingApproval"})
	hausmeister := altAnlegen(t, s.db, imMai, altAntrag{status: "Open"})
	altStelle(t, s.db, hausmeister, "Hausmeister", domain.StatusPendingApproval)
	kalender := altAnlegen(t, s.db, imMai, altAntrag{status: "Open"})
	altStelle(t, s.db, kalender, "calendar", domain.StatusPendingApproval)

	if err := goose.UpTo(s.db, "migrations_pg", 51); err != nil {
		t.Fatalf("Migration 051: %v", err)
	}

	faelle := []struct {
		name  string
		id    int
		stand domain.TaskStatus
		zeile []string
	}{
		{"offener Link", offen, domain.StatusPendingApproval, []string{"PendingApproval: "}},
		{"Link tot, weil eine andere Stelle zuerst antwortete", verwaist, domain.StatusPendingApproval, []string{"PendingApproval: "}},
		{"entschieden, Zweigleitung hat nie geantwortet", entschieden, domain.StatusRejected, nil},
		{"Ablehnung doppelt vermerkt", doppelt, domain.StatusRejected, []string{"Rejected: zu heiß"}},
		{"Zustimmung mit Kommentar", zugestimmt, domain.StatusApproved, []string{"Approved: passt"}},
		{"Vermerke anderer Stellen", andere, domain.StatusOpen, nil},
		{"wartete auf niemanden", ohneLink, domain.StatusOpen, nil},
		{"Hausmeister fehlt noch", hausmeister, domain.StatusPendingApproval, nil},
		{"Kalender-Zeile ohne Link", kalender, domain.StatusOpen, nil},
	}
	for _, f := range faelle {
		erwarteStand(t, s, f.id, f.stand, f.name)
		if got := zweigleitungVon(t, s, f.id); len(got) != len(f.zeile) || (len(got) == 1 && got[0] != f.zeile[0]) {
			t.Errorf("%s: Zweigleitung %q, erwartet %q", f.name, got, f.zeile)
		}
	}

	// Der Link aus der alten Mail gilt weiter und führt zur Antwort; der heutige Code braucht
	// dafür das ganze Schema.
	if err := goose.Up(s.db, "migrations_pg"); err != nil && !errors.Is(err, goose.ErrNoNextVersion) {
		t.Fatalf("bis zum Ende: %v", err)
	}
	if err := antwortZumLink(s, ctx, "alter-link", domain.StatusApproved, ""); err != nil {
		t.Errorf("alter Link nach der Migration: %v", err)
	}
	erwarteStand(t, s, offen, domain.StatusOpen, "nach der Antwort über den alten Link")
	// Ohne Ablauf gilt die alte Frist: 14 Tage ab Einreichung.
	if a, err := s.GetApprovalByToken(ctx, "verwaister-link"); err != nil || a.ExpiresAt == nil ||
		a.ExpiresAt.Sub(vorZweiTagen.Add(14*24*time.Hour)).Abs() > time.Second {
		t.Errorf("verwaister Link: %+v, %v", a, err)
	}

	var grund sql.NullString
	if err := s.db.QueryRow("SELECT rejection_reason FROM tasks WHERE id = $1", andere).Scan(&grund); err != nil || grund.Valid {
		t.Errorf("Einwand im Ablehnungsgrund eines offenen Antrags: %v %v", grund, err)
	}
	if err := s.db.QueryRow("SELECT rejection_reason FROM tasks WHERE id = $1", entschieden).Scan(&grund); err != nil || grund.String != "zu teuer" {
		t.Errorf("Ablehnungsgrund eines entschiedenen Antrags: %v %v", grund, err)
	}
	var n int
	if err := s.db.QueryRow("SELECT COUNT(*) FROM task_approvals WHERE role = 'calendar'").Scan(&n); err != nil || n != 0 {
		t.Errorf("Kalender-Zeilen: %d %v", n, err)
	}
	if _, err := s.db.Exec("SELECT approval_token_hash FROM tasks"); err == nil {
		t.Error("tasks.approval_token_hash gibt es noch")
	}
}

// Der Weg zurück stellt den offenen Link wieder an den Antrag.
func TestMigration051_Zurueck(t *testing.T) {
	s := NewTestStore(t)
	id := antragMitStellen(t, s, stelle("Zweigleitung", domain.StatusPendingApproval), stelle("Technik", domain.StatusPendingApproval))
	if err := goose.DownTo(s.db, "migrations_pg", 50); err != nil {
		t.Fatalf("zurück auf 050: %v", err)
	}
	var hash string
	if err := s.db.QueryRow("SELECT approval_token_hash FROM tasks WHERE id = $1", id).Scan(&hash); err != nil || hash != util.HashToken("link-Zweigleitung") {
		t.Errorf("Link am Antrag: %q %v", hash, err)
	}
	var rollen []string
	rows, err := s.db.Query("SELECT role FROM task_approvals WHERE task_id = $1", id)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var r string
		if err := rows.Scan(&r); err != nil {
			t.Fatal(err)
		}
		rollen = append(rollen, r)
	}
	if len(rollen) != 1 || rollen[0] != "Technik" {
		t.Errorf("Beteiligungen nach dem Weg zurück: %v", rollen)
	}
	if err := goose.UpTo(s.db, "migrations_pg", 51); err != nil && !errors.Is(err, goose.ErrNoNextVersion) {
		t.Fatalf("wieder vor: %v", err)
	}
}
