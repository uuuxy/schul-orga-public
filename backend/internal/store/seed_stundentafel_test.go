package store

// Die Stundentafel einer neuen Datenbank und die Migration 065, die alte Reste bei den Fächern aufräumt.

import (
	"context"
	"strings"
	"testing"

	"github.com/pressly/goose/v3"
)

func TestSeedStundentafel_NurWennLeer(t *testing.T) {
	s, ctx := NewTestStore(t), context.Background()
	pruefe(t, s.SeedStundentafel(ctx)) // jedes Fach der Vorgabe gibt es, sonst scheitert der Fremdschlüssel
	if got := spalte(t, s.db, `SELECT DISTINCT branch || MIN(grade) OVER (PARTITION BY branch) || '-' || MAX(grade) OVER (PARTITION BY branch) FROM curriculum_hours ORDER BY 1`); strings.Join(got, " ") != "F5-6 G5-10 H5-9 R5-10" {
		t.Errorf("Zweige und Jahrgänge: %v", got)
	}
	if _, err := s.db.Exec(`DELETE FROM curriculum_hours WHERE branch <> 'F'; UPDATE curriculum_hours SET hours_per_week = 9`); err != nil {
		t.Fatal(err)
	}
	pruefe(t, s.SeedStundentafel(ctx))
	if got := spalte(t, s.db, `SELECT DISTINCT branch || hours_per_week FROM curriculum_hours`); strings.Join(got, " ") != "F9" {
		t.Errorf("eine gefüllte Stundentafel bleibt, wie sie ist: %v", got)
	}
}

func TestMigration065_ListenWerdenEinzelneFaecher(t *testing.T) {
	s, ctx := NewTestStore(t), context.Background()
	if err := goose.DownTo(s.db, "migrations_pg", 64); err != nil {
		t.Fatalf("zurück auf 064: %v", err)
	}
	for _, sql := range []string{
		`INSERT INTO users (id, email, kuerzel) VALUES (901, 'fla@schule.test', 'FLA'), (902, 'mue@schule.test', 'MUE')`,
		`INSERT INTO subjects (id, name) VALUES ('BIO,CH', 'BIO,CH'), ('M, LBÄB,XYZ', 'M, LBÄB,XYZ'), ('LEH_Faecher', 'LEH_Faecher')`,
		`INSERT INTO teacher_qualifications (user_id, subject_id) VALUES (901, 'BIO,CH'), (901, 'BIO'), (902, 'M, LBÄB,XYZ'), (902, 'LEH_Faecher')`,
		`INSERT INTO curriculum_hours (branch, grade, subject_id, hours_per_week) VALUES ('G', 10, 'M', 4), ('G', 11, 'M', 4)`,
	} {
		if _, err := s.db.Exec(sql); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	if err := goose.UpTo(s.db, "migrations_pg", 65); err != nil {
		t.Fatalf("Migration 065: %v", err)
	}
	if got := strings.Join(spalte(t, s.db, `SELECT user_id || '=' || subject_id FROM teacher_qualifications ORDER BY 1`), " "); got != "901=BIO 901=CH 902=LBÄB 902=M" {
		t.Errorf("Fächer der Lehrkräfte: %s", got)
	}
	faecher, err := s.GetAllSubjects(ctx)
	pruefe(t, err)
	for _, f := range faecher {
		if strings.Contains(f.ID, ",") || f.ID == "LEH_Faecher" || f.Name == "Klassenlehrer" {
			t.Errorf("übrig geblieben: %+v", f)
		}
	}
	if got := spalte(t, s.db, `SELECT grade::text FROM curriculum_hours`); strings.Join(got, " ") != "10" {
		t.Errorf("Jahrgänge der Stundentafel: %v", got)
	}
}
