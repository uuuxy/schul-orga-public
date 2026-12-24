// kurse.go – Die Kurse der Oberstufe (Planungsseite, „Vorbereiten“), je Kurs eine Zeile: ein Fach in
// einer Spalte der Matrix mit seinen Stunden. Die Spalten (12GK3) stehen in classes, damit Wünsche
// und Zuteilungen für Klassen und Kurse dieselben sind.
package store

import (
	"context"
	"database/sql"
	"fmt"
	"slices"

	"github.com/lib/pq"

	"schul-orga/backend/internal/domain"
)

func (s *Store) kurse(ctx context.Context, schoolYear string) ([]domain.Kurs, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT k.class_id, c.name, c.grade_level, k.subject_id, k.stunden
		FROM kurse k JOIN classes c ON c.id = k.class_id WHERE c.school_year = $1`, schoolYear)
	if err != nil {
		return nil, fmt.Errorf("Kurse lesen: %w", err)
	}
	defer rows.Close()
	liste := []domain.Kurs{}
	for rows.Next() {
		var k domain.Kurs
		if err := rows.Scan(&k.ClassID, &k.Spalte, &k.Jahrgang, &k.SubjectID, &k.Stunden); err != nil {
			return nil, fmt.Errorf("Kurse lesen: %w", err)
		}
		liste = append(liste, k)
	}
	return liste, rows.Err()
}

// GetKursjahrgaenge liefert die drei Jahrgänge der Oberstufe mit der Zahl der Kurse je Fach.
func (s *Store) GetKursjahrgaenge(ctx context.Context, schoolYear string) ([]domain.Kursjahrgang, error) {
	faecher, err := s.GetAllSubjects(ctx)
	if err != nil {
		return nil, err
	}
	kurse, err := s.kurse(ctx, schoolYear)
	if err != nil {
		return nil, err
	}
	return domain.Kursjahrgaenge(faecher, kurse), nil
}

// SetzeKurse ersetzt die Kurse eines Jahrgangs. Hängen an einem Kurs, der wegfällt, Wünsche oder
// Zuteilungen, kommt ein KlassenBelegtError, und es ändert sich nichts; mit trotzdem verschwinden
// die Einträge mit dem Kurs.
func (s *Store) SetzeKurse(ctx context.Context, schoolYear string, j domain.Kursjahrgang, trotzdem bool) error {
	spalten, faecher, stunden := []string{}, []string{}, []int{} // ohne Kurs leer, nicht NULL
	for _, k := range j.Einzeln() {
		spalten, faecher, stunden = append(spalten, k.Spalte), append(faecher, k.SubjectID), append(stunden, k.Stunden)
	}
	return s.inTransaktion(ctx, func(tx *sql.Tx) error {
		if !trotzdem {
			if err := pruefeKurseUnbelegt(ctx, tx, schoolYear, j.Jahrgang, spalten, faecher); err != nil {
				return err
			}
		}
		if err := legeKlassenAn(ctx, tx, schoolYear, kursspalten(j.Jahrgang, spalten)); err != nil {
			return err
		}
		jahrgang := []any{schoolYear, j.Jahrgang, domain.Oberstufe}
		for _, schritt := range []struct {
			sql string
			mit []any
		}{
			{`DELETE FROM classes WHERE school_year = $1 AND grade_level = $2 AND school_type = $3 AND name <> ALL($4)`, []any{pq.Array(spalten)}},
			{`DELETE FROM kurse k USING classes c WHERE c.id = k.class_id AND c.school_year = $1 AND c.grade_level = $2 AND c.school_type = $3`, nil},
			{`INSERT INTO kurse (class_id, subject_id, stunden)
			  SELECT c.id, k.fach, k.stunden FROM UNNEST($4::text[], $5::text[], $6::int[]) AS k(spalte, fach, stunden)
			  JOIN classes c ON c.name = k.spalte AND c.school_year = $1 AND c.grade_level = $2 AND c.school_type = $3`,
				[]any{pq.Array(spalten), pq.Array(faecher), pq.Array(stunden)}},
			{ohneKurs("wishes"), nil},
			{ohneKurs("zuteilungen"), nil},
		} {
			if _, err := tx.ExecContext(ctx, schritt.sql, slices.Concat(jahrgang, schritt.mit)...); err != nil {
				return fmt.Errorf("SetzeKurse: %w", err)
			}
		}
		return nil
	})
}

// ohneKurs löscht aus wishes oder zuteilungen, was zu keinem Kurs des Jahrgangs mehr gehört.
func ohneKurs(tabelle string) string {
	return `DELETE FROM ` + tabelle + ` e USING classes c
		WHERE c.id = e.class_id AND c.school_year = $1 AND c.grade_level = $2 AND c.school_type = $3
		  AND NOT EXISTS (SELECT 1 FROM kurse k WHERE k.class_id = e.class_id AND k.subject_id = e.subject_id)`
}

// kursspalten: jede Spalte einmal.
func kursspalten(jahrgang int, namen []string) []domain.Class {
	spalten := []domain.Class{}
	for _, name := range slices.Compact(slices.Sorted(slices.Values(namen))) {
		spalten = append(spalten, domain.Class{Name: name, GradeLevel: jahrgang, SchoolType: domain.Oberstufe})
	}
	return spalten
}

// pruefeKurseUnbelegt zählt die Einträge zu Kursen, die es danach nicht mehr gibt.
func pruefeKurseUnbelegt(ctx context.Context, tx *sql.Tx, schoolYear string, jahrgang int, spalten, faecher []string) error {
	belegt := KlassenBelegtError{}
	err := tx.QueryRowContext(ctx, `
		WITH eintraege AS (
			SELECT class_id, subject_id, SUM(wunsch) AS wuensche, SUM(1 - wunsch) AS zuteilungen
			FROM (SELECT class_id, subject_id, 1 AS wunsch FROM wishes
			      UNION ALL SELECT class_id, subject_id, 0 FROM zuteilungen) e
			GROUP BY class_id, subject_id)
		SELECT COALESCE(array_agg(f.name || ' ' || c.name ORDER BY f.name, c.name), '{}'),
		       COALESCE(SUM(e.wuensche), 0), COALESCE(SUM(e.zuteilungen), 0)
		FROM eintraege e
		JOIN classes c ON c.id = e.class_id AND c.school_year = $1 AND c.grade_level = $2 AND c.school_type = $3
		JOIN subjects f ON f.id = e.subject_id
		WHERE NOT EXISTS (SELECT 1 FROM UNNEST($4::text[], $5::text[]) AS k(spalte, fach)
		                  WHERE k.spalte = c.name AND k.fach = e.subject_id)`,
		schoolYear, jahrgang, domain.Oberstufe, pq.Array(spalten), pq.Array(faecher)).
		Scan(pq.Array(&belegt.Klassen), &belegt.Wuensche, &belegt.Zuteilungen)
	if err != nil {
		return fmt.Errorf("SetzeKurse: %w", err)
	}
	if len(belegt.Klassen) > 0 {
		return &belegt
	}
	return nil
}
