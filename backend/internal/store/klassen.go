// klassen.go – Die Klassen eines Schuljahres (Planungsseite, „Vorbereiten“).
//
// Wie viele Klassen ein Jahrgang in einem Zweig hat, sagen die Klassen selbst; eine zweite Liste
// mit Sollzahlen gibt es nicht mehr (Migration 058).
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/lib/pq"

	"schul-orga/backend/internal/domain"
)

// ErrKlassenVorhanden: Die Vorlage gibt es nur für ein Schuljahr ohne Klassen.
var ErrKlassenVorhanden = errors.New("classes already exist")

// KlassenBelegtError: Zu den Klassen, die wegfallen würden, gibt es schon Einträge.
type KlassenBelegtError struct {
	Klassen               []string
	Wuensche, Zuteilungen int
}

func (e *KlassenBelegtError) Error() string {
	return fmt.Sprintf("classes in use: %s", strings.Join(e.Klassen, ", "))
}

// GetKlassen liefert die Klassen eines Schuljahres, geordnet nach Jahrgang, Zweig und Nummer
// (10g10 hinter 10g9).
func (s *Store) GetKlassen(ctx context.Context, schoolYear string) ([]domain.Class, error) {
	return klassenVon(ctx, s.db, schoolYear)
}

type abfrager interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

func klassenVon(ctx context.Context, db abfrager, schoolYear string) ([]domain.Class, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT id, name, grade_level, school_type FROM classes WHERE school_year = $1
		ORDER BY grade_level, regexp_replace(name, '\d+$', ''), length(name), name`, schoolYear)
	if err != nil {
		return nil, fmt.Errorf("GetKlassen: %w", err)
	}
	defer rows.Close()

	klassen := []domain.Class{}
	for rows.Next() {
		var k domain.Class
		if err := rows.Scan(&k.ID, &k.Name, &k.GradeLevel, &k.SchoolType); err != nil {
			return nil, fmt.Errorf("GetKlassen: %w", err)
		}
		klassen = append(klassen, k)
	}
	return klassen, rows.Err()
}

// SetzeKlassenzahl legt fehlende Klassen an und löscht überzählige, die mit der höchsten Nummer
// zuerst. Hängen an ihnen Wünsche oder Zuteilungen, kommt ein KlassenBelegtError, und es ändert
// sich nichts; mit trotzdem verschwinden die Einträge mit den Klassen. Stehen Stunden dabei, gelten
// sie ab diesem Schuljahr.
func (s *Store) SetzeKlassenzahl(ctx context.Context, schoolYear string, k domain.Klassenzahl, trotzdem bool) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("SetzeKlassenzahl: %w", err)
	}
	defer tx.Rollback()

	namen := make([]string, 0, k.Anzahl)
	for n := 1; n <= k.Anzahl; n++ {
		namen = append(namen, k.Klassenname(n))
	}
	if !trotzdem {
		if err := pruefeUnbelegt(ctx, tx, schoolYear, k.Klassengruppe, namen); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `
		DELETE FROM classes WHERE school_year = $1 AND grade_level = $2 AND school_type = $3 AND name <> ALL($4)`,
		schoolYear, k.Jahrgang, k.Schulform(), pq.Array(namen)); err != nil {
		return fmt.Errorf("SetzeKlassenzahl: %w", err)
	}
	if err := legeKlassenAn(ctx, tx, schoolYear, klassenMit(namen, k.Klassengruppe)); err != nil {
		return err
	}
	if len(k.Stunden) > 0 {
		if err := setzeStundentafel(ctx, tx, schoolYear, k.Klassengruppe); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// pruefeUnbelegt zählt die Einträge der Klassen, die nicht in bleiben stehen.
func pruefeUnbelegt(ctx context.Context, tx *sql.Tx, schoolYear string, g domain.Klassengruppe, bleiben []string) error {
	belegt := KlassenBelegtError{}
	err := tx.QueryRowContext(ctx, `
		WITH weg AS (
			SELECT c.id, c.name,
			       (SELECT COUNT(*) FROM wishes w WHERE w.class_id = c.id) AS wuensche,
			       (SELECT COUNT(*) FROM zuteilungen z WHERE z.class_id = c.id) AS zuteilungen
			FROM classes c
			WHERE c.school_year = $1 AND c.grade_level = $2 AND c.school_type = $3 AND c.name <> ALL($4))
		SELECT COALESCE(array_agg(name ORDER BY id), '{}'), COALESCE(SUM(wuensche), 0), COALESCE(SUM(zuteilungen), 0)
		FROM weg WHERE wuensche + zuteilungen > 0`,
		schoolYear, g.Jahrgang, g.Schulform(), pq.Array(bleiben)).
		Scan(pq.Array(&belegt.Klassen), &belegt.Wuensche, &belegt.Zuteilungen)
	if err != nil {
		return fmt.Errorf("SetzeKlassenzahl: %w", err)
	}
	if len(belegt.Klassen) > 0 {
		return &belegt
	}
	return nil
}

func klassenMit(namen []string, g domain.Klassengruppe) []domain.Class {
	klassen := make([]domain.Class, 0, len(namen))
	for _, name := range namen {
		klassen = append(klassen, domain.Class{Name: name, GradeLevel: g.Jahrgang, SchoolType: g.Schulform()})
	}
	return klassen
}

// legeKlassenAn legt Klassen an; was es in dem Schuljahr schon gibt, bleibt.
func legeKlassenAn(ctx context.Context, tx *sql.Tx, schoolYear string, klassen []domain.Class) error {
	var namen, schulformen []string
	var stufen []int
	for _, k := range klassen {
		namen, stufen, schulformen = append(namen, k.Name), append(stufen, k.GradeLevel), append(schulformen, k.SchoolType)
	}
	_, err := tx.ExecContext(ctx, `
		INSERT INTO classes (school_year, name, grade_level, school_type)
		SELECT $1, t.name, t.stufe, t.schulform FROM UNNEST($2::text[], $3::int[], $4::text[]) AS t(name, stufe, schulform)
		ON CONFLICT (school_year, name) DO NOTHING`,
		schoolYear, pq.Array(namen), pq.Array(stufen), pq.Array(schulformen))
	if err != nil {
		return fmt.Errorf("Klassen anlegen: %w", err)
	}
	return nil
}

// UebernimmKlassenvorlage legt die üblichen Klassen der Schule an (domain.Klassenvorlage), nur in
// einem Schuljahr, das noch keine hat. Kurse der Oberstufe dürfen schon da sein.
func (s *Store) UebernimmKlassenvorlage(ctx context.Context, schoolYear string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("UebernimmKlassenvorlage: %w", err)
	}
	defer tx.Rollback()

	vorhanden, err := klassenVon(ctx, tx, schoolYear)
	if err != nil {
		return err
	}
	if len(domain.OhneOberstufe(vorhanden)) > 0 {
		return ErrKlassenVorhanden
	}
	klassen := []domain.Class{}
	for _, k := range domain.Klassenvorlage() {
		for n := 1; n <= k.Anzahl; n++ {
			klassen = append(klassen, klassenMit([]string{k.Klassenname(n)}, k.Klassengruppe)...)
		}
	}
	if err := legeKlassenAn(ctx, tx, schoolYear, klassen); err != nil {
		return err
	}
	return tx.Commit()
}
