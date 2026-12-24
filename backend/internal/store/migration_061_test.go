package store

// Die Migration 061 nimmt Termin und Klasse aus den Angaben und macht aus maskierten Zeichen wieder
// Text. Was sich nicht lesen lässt, darf sie weder verlieren noch aufhalten.

import (
	"database/sql"
	"testing"

	"github.com/pressly/goose/v3"
)

func TestMigration061_TerminUndKlasseNurAmAntrag(t *testing.T) {
	s := NewTestStore(t)
	if err := goose.DownTo(s.db, "migrations_pg", 60); err != nil {
		t.Fatalf("zurück auf 060: %v", err)
	}
	faelle := []struct {
		name, titel, termin, angaben       string
		sollTitel, sollTermin, sollAngaben string
	}{
		{
			name: "Termin am Antrag gilt", titel: "Kunst &amp; Musik &lt;3", termin: "2027-03-10",
			angaben:   `{"date":"2027-01-01","day_of_week":"Mittwoch","class_name":"7a","destination":"Zoo \u0026amp; Park, \u0026#34;Süd\u0026#34;"}`,
			sollTitel: "Kunst & Musik <3", sollTermin: "2027-03-10", sollAngaben: `{"destination": "Zoo & Park, \"Süd\""}`,
		},
		{
			name: "Termin nur in den Angaben", titel: "Raum", angaben: `{"date":"2027-04-02","reason":"Beamer"}`,
			sollTitel: "Raum", sollTermin: "2027-04-02", sollAngaben: `{"reason": "Beamer"}`,
		},
		{
			name: "Stunde ohne Vertretung", titel: "Keine Vertretung", termin: "2027-04-02",
			angaben:   `{"mitteilung_type":"keine_vertretung","keine_vertretung_stunde":"3","single_hour":"","is_single_hour":false}`,
			sollTitel: "Keine Vertretung", sollTermin: "2027-04-02",
			sollAngaben: `{"single_hour": "3", "is_single_hour": true, "mitteilung_type": "keine_vertretung"}`,
		},
		{
			name: "unlesbare Angaben", titel: "Kaputt", termin: "2027-04-02", angaben: `{"date":`,
			sollTitel: "Kaputt", sollTermin: "2027-04-02", sollAngaben: `{"date":`,
		},
		{
			name: "unlesbarer Termin", titel: "Alt", angaben: `{"date":"bald"}`,
			sollTitel: "Alt", sollAngaben: `{"date":"bald"}`,
		},
		{name: "ohne Angaben", titel: "Sonstiges", termin: "2027-04-02", sollTitel: "Sonstiges", sollTermin: "2027-04-02"},
	}
	ids := make([]int, len(faelle))
	for i, f := range faelle {
		pruefe(t, s.db.QueryRow(`
			INSERT INTO tasks (title, description, teacher_code, requestor_email, status, category, class, created_at, due_date, details)
			VALUES ($1, '', 'LK', 'lk@schule.test', 'Open', 'Sonstiges', '7a', NOW(), NULLIF($2, '')::date, $3)
			RETURNING id`, f.titel, f.termin, f.angaben).Scan(&ids[i]))
	}
	if err := goose.UpTo(s.db, "migrations_pg", 61); err != nil {
		t.Fatalf("Migration 061: %v", err)
	}
	for i, f := range faelle {
		var titel, angaben string
		var termin sql.NullString
		pruefe(t, s.db.QueryRow(`SELECT title, due_date::text, details FROM tasks WHERE id = $1`, ids[i]).Scan(&titel, &termin, &angaben))
		if titel != f.sollTitel || termin.String != f.sollTermin || angaben != f.sollAngaben {
			t.Errorf("%s:\n%q %q %s\nerwartet\n%q %q %s", f.name, titel, termin.String, angaben, f.sollTitel, f.sollTermin, f.sollAngaben)
		}
	}
}
