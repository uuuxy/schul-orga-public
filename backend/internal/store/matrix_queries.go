// matrix_queries.go – Was die Planungsmatrix aufspannt: Klassen, Fächer und Stundentafel.
package store

import (
	"context"
	"fmt"

	"schul-orga/backend/internal/domain"
)

const (
	spaltenFach  = `SELECT id, name, COALESCE(is_special_role, false) FROM subjects `
	alleFaecher  = spaltenFach + `ORDER BY name`
	meineFaecher = spaltenFach + `WHERE id IN (SELECT subject_id FROM teacher_qualifications WHERE user_id = $1) ORDER BY name`
	// faecherDerPlanung: die Fächer der Stundentafel und der Kurse, dazu die Sonderrollen wie die
	// Klassenleitung.
	faecherDerPlanung = spaltenFach + `
		WHERE is_special_role OR id IN (SELECT subject_id FROM curriculum_hours WHERE hours_per_week > 0)
		   OR id IN (SELECT subject_id FROM kurse) ORDER BY name`
)

func (s *Store) faecher(ctx context.Context, abfrage string, args ...any) ([]domain.Subject, error) {
	rows, err := s.db.QueryContext(ctx, abfrage, args...)
	if err != nil {
		return nil, fmt.Errorf("Fächer lesen: %w", err)
	}
	defer rows.Close()
	liste := []domain.Subject{}
	for rows.Next() {
		var f domain.Subject
		if err := rows.Scan(&f.ID, &f.Name, &f.IsSpecialRole); err != nil {
			return nil, fmt.Errorf("Fächer lesen: %w", err)
		}
		liste = append(liste, f)
	}
	return liste, rows.Err()
}

// GetAllSubjects liefert alle Fächer.
func (s *Store) GetAllSubjects(ctx context.Context) ([]domain.Subject, error) {
	return s.faecher(ctx, alleFaecher)
}

// GetMatrixData liefert die Klassen des Schuljahres, die Stundentafel, die Kurse der Oberstufe und
// die Fächer, die darin stehen, dazu die Sonderrollen wie die Klassenleitung.
func (s *Store) GetMatrixData(ctx context.Context, schoolYear string) (*domain.MatrixData, error) {
	klassen, err := s.GetKlassen(ctx, schoolYear)
	if err != nil {
		return nil, err
	}
	data := &domain.MatrixData{Classes: klassen}
	if data.Subjects, err = s.faecher(ctx, faecherDerPlanung); err != nil {
		return nil, err
	}
	if data.Kurse, err = s.kurse(ctx, schoolYear); err != nil {
		return nil, err
	}
	data.CurriculumHours, err = s.stundentafel(ctx, schoolYear)
	return data, err
}
