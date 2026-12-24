package store

// Die Migration 052 legt das Protokoll an und schreibt den Verlauf der Altdaten hinein, so wie
// ihn die Oberfläche bisher aus Antrag und Beteiligungen zusammensetzte. Die Altdaten bilden
// nach, was am 14.11.2026 auf dem Testserver lag, auch die Antworten der Zweigleitung ohne
// Zeitpunkt aus Migration 051.

import (
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/pressly/goose/v3"
)

// alt051 schreibt einen Antrag im Schema von Migration 051.
func alt051(t *testing.T, db *sql.DB, status string, erstellt time.Time, entschieden *time.Time, grund string) int {
	t.Helper()
	var id int
	err := db.QueryRow(`
		INSERT INTO tasks (title, description, teacher_code, requestor_email, status, category, class, created_at, decision_at, rejection_reason)
		VALUES ('Alt', '', 'LK', 'lk@schule.test', $1, 'Tagesexkursion', '5a', $2, $3, NULLIF($4, ''))
		RETURNING id`, status, erstellt, entschieden, grund).Scan(&id)
	if err != nil {
		t.Fatalf("Altantrag: %v", err)
	}
	return id
}

func altBeteiligt(t *testing.T, db *sql.DB, taskID int, rolle, status string, angefragt time.Time, geantwortet *time.Time, kommentar string) {
	t.Helper()
	if _, err := db.Exec(`INSERT INTO task_approvals (task_id, role, email, status, created_at, resolved_at, comment)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`, taskID, rolle, rolle+"@schule.test", status, angefragt, geantwortet, kommentar); err != nil {
		t.Fatal(err)
	}
}

func TestMigration052_VerlaufDerAltdaten(t *testing.T) {
	s := NewTestStore(t)
	if err := goose.DownTo(s.db, "migrations_pg", 51); err != nil {
		t.Fatalf("zurück auf 051: %v", err)
	}
	t0 := time.Date(2026, 5, 4, 8, 0, 0, 0, time.UTC)
	stunde := func(n int) *time.Time { z := t0.Add(time.Duration(n) * time.Hour); return &z }

	// Abgelehnt: Hausmeister mit Einwand, Zweigleitung aus den Notizen übernommen (ohne Zeit).
	abgelehnt := alt051(t, s.db, "Rejected", t0, stunde(5), "zu teuer")
	altBeteiligt(t, s.db, abgelehnt, "Zweigleitung", "Rejected", t0, nil, "zu heiß")
	altBeteiligt(t, s.db, abgelehnt, "Hausmeister", "Rejected", *stunde(1), stunde(3), "Halle belegt")
	// Genehmigt, die Presse nur zur Kenntnis. Die Antwort der Technik kam vor ihrer Anfrage
	// an die Presse; die Reihenfolge folgt der Zeit.
	genehmigt := alt051(t, s.db, "Approved", t0, stunde(4), "")
	altBeteiligt(t, s.db, genehmigt, "Presse", "Notified", *stunde(2), nil, "")
	altBeteiligt(t, s.db, genehmigt, "Technik", "Approved", t0, stunde(1), "")
	// Offen, die Zweigleitung fehlt noch; zurückgezogen mit offener Anfrage.
	offen := alt051(t, s.db, "PendingApproval", t0, nil, "")
	altBeteiligt(t, s.db, offen, "Zweigleitung", "PendingApproval", t0, nil, "")
	zurueck := alt051(t, s.db, "Withdrawn", t0, stunde(2), "")
	altBeteiligt(t, s.db, zurueck, "Technik", "PendingApproval", t0, nil, "")

	if err := goose.UpTo(s.db, "migrations_pg", 52); err != nil {
		t.Fatalf("Migration 052: %v", err)
	}

	faelle := []struct {
		name string
		id   int
		soll string
	}{
		{"abgelehnt", abgelehnt, "eingereicht (lk@schule.test) | angefragt Zweigleitung | einwand Zweigleitung: zu heiß (Zweigleitung@schule.test)" +
			" | angefragt Hausmeister | einwand Hausmeister: Halle belegt (Hausmeister@schule.test) | abgelehnt: zu teuer"},
		{"genehmigt", genehmigt, "eingereicht (lk@schule.test) | angefragt Technik | zugestimmt Technik (Technik@schule.test) | informiert Presse | genehmigt"},
		{"offen", offen, "eingereicht (lk@schule.test) | angefragt Zweigleitung"},
		{"zurückgezogen", zurueck, "eingereicht (lk@schule.test) | angefragt Technik | zurueckgezogen (lk@schule.test)"},
	}
	for _, f := range faelle {
		verlauf := verlaufVon(t, s, f.id)
		if got := verlaufAls(verlauf); got != f.soll {
			t.Errorf("%s:\n%s\nerwartet:\n%s", f.name, got, f.soll)
		}
	}

	// Die Antwort ohne bekannten Zeitpunkt bekommt keine erfundene Zeit.
	v := verlaufVon(t, s, abgelehnt)
	if v[2].Zeit != nil || v[4].Zeit == nil || !v[4].Zeit.Equal(*stunde(3)) || !v[5].Zeit.Equal(*stunde(5)) {
		t.Errorf("Zeitpunkte: %v %v %v", v[2].Zeit, v[4].Zeit, v[5].Zeit)
	}

	// Der Weg zurück entfernt das Protokoll, wieder vor legt es neu an.
	if err := goose.DownTo(s.db, "migrations_pg", 51); err != nil {
		t.Fatalf("zurück: %v", err)
	}
	if err := goose.UpTo(s.db, "migrations_pg", 52); err != nil && !errors.Is(err, goose.ErrNoNextVersion) {
		t.Fatalf("wieder vor: %v", err)
	}
	if got := verlaufAls(verlaufVon(t, s, offen)); got != faelle[2].soll {
		t.Errorf("nach zurück und vor: %s", got)
	}
}
