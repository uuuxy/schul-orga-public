package store

// Die Migration 058 gibt jedem Schuljahr eigene Klassen. Bestehende Wünsche und Zuteilungen
// müssen danach an der Klasse ihres Jahres hängen, und es darf keiner verloren gehen. Die
// Altdaten bilden nach, was am 20.12.2026 auf dem Testserver lag: Klassen einmal für alle
// Jahre, Wünsche aus zwei Schuljahren, Zuteilungen aus einem.

import (
	"database/sql"
	"fmt"
	"reflect"
	"testing"

	"github.com/pressly/goose/v3"

	"schul-orga/backend/internal/util"
)

// spalte liest eine Textspalte als Liste.
func spalte(t *testing.T, db *sql.DB, abfrage string, args ...any) []string {
	t.Helper()
	rows, err := db.Query(abfrage, args...)
	if err != nil {
		t.Fatalf("%s: %v", abfrage, err)
	}
	defer rows.Close()
	werte := []string{}
	for rows.Next() {
		var w string
		if err := rows.Scan(&w); err != nil {
			t.Fatal(err)
		}
		werte = append(werte, w)
	}
	return werte
}

func ausfuehren(t *testing.T, db *sql.DB, befehle ...string) {
	t.Helper()
	for _, b := range befehle {
		if _, err := db.Exec(b); err != nil {
			t.Fatalf("%s: %v", b, err)
		}
	}
}

// eintraege: jeder Wunsch und jede Zuteilung mit dem Namen ihrer Klasse.
func eintraege(t *testing.T, db *sql.DB) []string {
	return spalte(t, db, `
		SELECT 'Wunsch ' || w.school_year || ' ' || c.name || ' ' || w.subject_id FROM wishes w JOIN classes c ON c.id = w.class_id
		UNION ALL
		SELECT 'Zuteilung ' || z.school_year || ' ' || c.name || ' ' || z.subject_id FROM zuteilungen z JOIN classes c ON c.id = z.class_id
		ORDER BY 1`)
}

func TestMigration058_KlassenJeSchuljahr(t *testing.T) {
	s := NewTestStore(t)
	if err := goose.DownTo(s.db, "migrations_pg", 57); err != nil {
		t.Fatalf("zurück auf 057: %v", err)
	}
	ausfuehren(t, s.db,
		`INSERT INTO users (id, email, kuerzel) VALUES (901, 'a@schule.test', 'AAA')`,
		`INSERT INTO classes (id, name, grade_level, school_type) VALUES (901, '5g1', 5, 'Gymnasium'), (902, '10r1', 10, 'Realschule')`,
		`INSERT INTO wishes (user_id, class_id, subject_id, school_year, priority) VALUES
			(901, 901, 'M', '24/25', 1), (901, 901, 'M', '25/26', 2), (901, 902, 'D', '25/26', 1)`,
		`INSERT INTO zuteilungen (school_year, class_id, subject_id, user_id, herkunft) VALUES ('25/26', 902, 'D', 901, 'hand')`,
		`INSERT INTO planning_settings (school_year, is_active, submission_deadline) VALUES ('23/24', false, '2024-05-01')`,
		`UPDATE school_years SET is_published = true WHERE year = '24/25'`,
		`INSERT INTO bedarf (id, label, prefix, type, soll) VALUES ('5g', '5 Gymnasium', '5g', 'KLASSE', 6)`)
	vorher := eintraege(t, s.db)

	if err := goose.UpTo(s.db, "migrations_pg", 58); err != nil {
		t.Fatalf("Migration 058: %v", err)
	}
	if nachher := eintraege(t, s.db); !reflect.DeepEqual(vorher, nachher) || len(nachher) != 4 {
		t.Errorf("Wünsche und Zuteilungen:\n%v\nerwartet:\n%v", nachher, vorher)
	}
	if fremd := spalte(t, s.db, `
		SELECT w.id::text FROM wishes w JOIN classes c ON c.id = w.class_id WHERE c.school_year <> w.school_year
		UNION ALL
		SELECT z.id::text FROM zuteilungen z JOIN classes c ON c.id = z.class_id WHERE c.school_year <> z.school_year`); len(fremd) > 0 {
		t.Errorf("Einträge an der Klasse eines anderen Jahres: %v", fremd)
	}
	jahre := map[string]bool{"23/24": true, "24/25": true, "25/26": true, util.CurrentSchoolYear(): true}
	soll := []string{}
	for jahr := range jahre {
		soll = append(soll, jahr+" 10r1", jahr+" 5g1")
	}
	klassen := spalte(t, s.db, `SELECT school_year || ' ' || name FROM classes`)
	if !gleicheMenge(klassen, soll) {
		t.Errorf("Klassen je Schuljahr: %v, erwartet %v", klassen, soll)
	}
	if jahr := spalte(t, s.db, `SELECT year FROM school_years WHERE published_at IS NOT NULL`); fmt.Sprint(jahr) != "[24/25]" {
		t.Errorf("veröffentlicht: %v, erwartet 24/25", jahr)
	}

	// Und zurück: wieder eine Zeile je Klasse, alle Einträge daran.
	if err := goose.DownTo(s.db, "migrations_pg", 57); err != nil {
		t.Fatalf("zurück auf 057 mit Daten: %v", err)
	}
	if klassen := spalte(t, s.db, `SELECT name FROM classes`); !gleicheMenge(klassen, []string{"10r1", "5g1"}) {
		t.Errorf("nach dem Zurück: Klassen %v", klassen)
	}
	if zurueck := eintraege(t, s.db); !reflect.DeepEqual(vorher, zurueck) {
		t.Errorf("nach dem Zurück:\n%v\nerwartet:\n%v", zurueck, vorher)
	}
}

func gleicheMenge(a, b []string) bool {
	zaehler := map[string]int{}
	for _, x := range a {
		zaehler[x]++
	}
	for _, x := range b {
		zaehler[x]--
	}
	for _, n := range zaehler {
		if n != 0 {
			return false
		}
	}
	return len(a) == len(b)
}
