// stundentafel.go – Wie viele Stunden ein Fach in den Klassen eines Jahrgangs hat. Eine Tafel gilt ab
// ihrem Schuljahr, bis es für den Jahrgang im Zweig eine neuere gibt; ohne Schuljahr ist sie die
// Vorgabe (seed_stundentafel.go).
package store

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/lib/pq"

	"schul-orga/backend/internal/domain"
)

// gueltigeTafel: die Zeilen, die im Schuljahr $1 gelten. Schuljahre („27/28“) ordnen sich als Text.
const gueltigeTafel = `(SELECT h.* FROM curriculum_hours h WHERE h.ab_schuljahr = (
	SELECT MAX(j.ab_schuljahr) FROM curriculum_hours j
	WHERE j.branch = h.branch AND j.grade = h.grade AND j.ab_schuljahr <= $1))`

func (s *Store) stundentafel(ctx context.Context, schoolYear string) ([]domain.CurriculumHour, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT grade, branch, subject_id, hours_per_week FROM `+gueltigeTafel+` t`, schoolYear)
	if err != nil {
		return nil, fmt.Errorf("Stundentafel lesen: %w", err)
	}
	defer rows.Close()
	tafel := []domain.CurriculumHour{}
	for rows.Next() {
		var h domain.CurriculumHour
		if err := rows.Scan(&h.Grade, &h.Branch, &h.SubjectID, &h.HoursPerWeek); err != nil {
			return nil, fmt.Errorf("Stundentafel lesen: %w", err)
		}
		tafel = append(tafel, h)
	}
	return tafel, rows.Err()
}

// GetKlassengruppen liefert die Klassen eines Schuljahres je Jahrgang und Zweig, mit den Stunden
// jedes Fachs.
func (s *Store) GetKlassengruppen(ctx context.Context, schoolYear string) ([]domain.Klassengruppe, error) {
	klassen, err := s.GetKlassen(ctx, schoolYear)
	if err != nil {
		return nil, err
	}
	faecher, err := s.GetAllSubjects(ctx)
	if err != nil {
		return nil, err
	}
	tafel, err := s.stundentafel(ctx, schoolYear)
	if err != nil {
		return nil, err
	}
	return domain.Klassengruppen(klassen, faecher, tafel), nil
}

// setzeStundentafel ersetzt die Tafel der Gruppe ab diesem Schuljahr, frühere behalten ihre.
func setzeStundentafel(ctx context.Context, tx *sql.Tx, schoolYear string, g domain.Klassengruppe) error {
	faecher, stunden := []string{}, []int{}
	for _, f := range g.Stunden {
		if f.Stunden > 0 {
			faecher, stunden = append(faecher, f.SubjectID), append(stunden, f.Stunden)
		}
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM curriculum_hours WHERE ab_schuljahr = $1 AND branch = $2 AND grade = $3`,
		schoolYear, g.Zweig, g.Jahrgang); err != nil {
		return fmt.Errorf("Stundentafel speichern: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO curriculum_hours (ab_schuljahr, branch, grade, subject_id, hours_per_week)
		SELECT $1, $2, $3, t.fach, t.stunden FROM UNNEST($4::text[], $5::int[]) AS t(fach, stunden)`,
		schoolYear, g.Zweig, g.Jahrgang, pq.Array(faecher), pq.Array(stunden)); err != nil {
		return fmt.Errorf("Stundentafel speichern: %w", err)
	}
	return nil
}
