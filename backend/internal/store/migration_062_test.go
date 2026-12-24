package store

// Die Migration 062 führt das Kollegium an einer Stelle zusammen. Doppelte Kürzel, Platzhalter,
// Entfernte und verwaiste Wunschzettel dürfen sie nicht aufhalten.

import (
	"context"
	"strings"
	"testing"

	"github.com/pressly/goose/v3"
)

func TestMigration062_Kollegium(t *testing.T) {
	s, ctx := NewTestStore(t), context.Background()
	if err := goose.DownTo(s.db, "migrations_pg", 61); err != nil {
		t.Fatalf("zurück auf 061: %v", err)
	}
	for _, sql := range []string{
		`INSERT INTO users (id, email, kuerzel, deleted_at) VALUES
			(901, 'mue@import.local', 'MUE', NULL), (902, 'Mueller@Schule.test', ' mue ', NULL), (903, 'muench@schule.test', 'MUE', NULL),
			(904, 'ohne@schule.test', NULL, NULL), (905, 'deleted_weg@schule.test', 'WEG', NOW() - INTERVAL '1 month'),
			(906, 'deleted_frueher@schule.test', 'FRU', NULL), (907, 'nur@import.local', 'NUR', NULL), (908, 'fla@schule.test', 'FLA', NULL)`,
		`INSERT INTO teacher_codes (email, code) VALUES ('fla@schule.test', 'FLA')`,
		`INSERT INTO wunschzettel (email, kuerzel, school_year, stunden_reduziert, deputat, sonstige_anmerkungen) VALUES
			('fla@schule.test', 'FLA', '26/27', 'Personalrat', 25, 'nicht die 7b'), ('muench@schule.test', 'MUE', '26/27', '', 20, ''),
			('niemand@schule.test', 'NIE', '26/27', '', 20, '')`,
	} {
		if _, err := s.db.Exec(sql); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	if err := goose.UpTo(s.db, "migrations_pg", 62); err != nil {
		t.Fatalf("Migration 062: %v", err)
	}
	if got := kollegium(t, s); got != "FLA=fla@schule.test MUE=mueller@schule.test NUR=" {
		t.Errorf("Kollegium: %s", got)
	}
	entfernt := spalte(t, s.db, `SELECT COALESCE(email, '-') FROM users WHERE deleted_at IS NOT NULL ORDER BY id`)
	if got := strings.Join(entfernt, " "); got != "- muench@schule.test ohne@schule.test weg@schule.test frueher@schule.test" {
		t.Errorf("entfernt: %s", got)
	}
	e, err := s.GetMeineEinsatzwuensche(ctx, 908, "26/27")
	pruefe(t, err)
	if e.Deputat == nil || *e.Deputat != 25 || e.Grund != "Personalrat" || e.Hinweis != "nicht die 7b" {
		t.Errorf("Angaben FLA: %+v", e)
	}
	// Münch bekommt sein eigenes Kürzel und damit seine Angaben zurück.
	l := eintragen(t, s, "muench@schule.test", "MÜN")
	if e, _ := s.GetMeineEinsatzwuensche(ctx, l.ID, "26/27"); l.ID != 903 || e.Deputat == nil {
		t.Errorf("zurückgeholt: %+v mit %+v", l, e)
	}
	if err := goose.DownTo(s.db, "migrations_pg", 61); err != nil {
		t.Fatalf("wieder zurück: %v", err)
	}
	if err := goose.UpTo(s.db, "migrations_pg", 62); err != nil {
		t.Fatalf("ein zweites Mal: %v", err)
	}
}
