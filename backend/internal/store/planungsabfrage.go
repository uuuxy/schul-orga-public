// planungsabfrage.go – Die Abfrage der Einsatzwünsche: ihre Frist und das Schuljahr, für das
// geplant wird (Tabelle planning_settings).
package store

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"schul-orga/backend/internal/domain"
)

// StarteAbfrage startet die Abfrage eines Schuljahrs, einmal: Mit dem Start gehen die Einladungen raus.
// Ist sie schon gestartet, auch im selben Augenblick, kommt domain.ErrInzwischenAnders.
func (s *Store) StarteAbfrage(ctx context.Context, schoolYear string, frist time.Time) error {
	ergebnis, err := s.db.ExecContext(ctx, `
		INSERT INTO planning_settings (school_year, is_active, submission_deadline)
		VALUES ($1, true, $2)
		ON CONFLICT (school_year) DO UPDATE SET is_active = true, submission_deadline = EXCLUDED.submission_deadline
		WHERE planning_settings.submission_deadline IS NULL`,
		schoolYear, frist)
	if err != nil {
		return fmt.Errorf("StarteAbfrage: %w", err)
	}
	if n, err := ergebnis.RowsAffected(); err != nil || n == 0 {
		return cmp.Or(err, domain.ErrInzwischenAnders)
	}
	return nil
}

// OeffneAbfrage setzt die Frist der Abfrage neu; eine beendete läuft damit wieder.
func (s *Store) OeffneAbfrage(ctx context.Context, schoolYear string, frist time.Time) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO planning_settings (school_year, is_active, submission_deadline)
		VALUES ($1, true, $2)
		ON CONFLICT (school_year) DO UPDATE SET is_active = true, submission_deadline = EXCLUDED.submission_deadline`,
		schoolYear, frist)
	if err != nil {
		return fmt.Errorf("OeffneAbfrage: %w", err)
	}
	return nil
}

// BeendeAbfrage beendet die Abfrage vor ihrer Frist.
func (s *Store) BeendeAbfrage(ctx context.Context, schoolYear string) error {
	if _, err := s.db.ExecContext(ctx,
		`UPDATE planning_settings SET is_active = false WHERE school_year = $1`, schoolYear); err != nil {
		return fmt.Errorf("BeendeAbfrage: %w", err)
	}
	return nil
}

// GetAbfrage liefert den Stand der Abfrage; ohne Datensatz wurde sie nie gestartet.
func (s *Store) GetAbfrage(ctx context.Context, schoolYear string) (domain.Abfrage, error) {
	a := domain.Abfrage{SchoolYear: schoolYear}
	err := s.db.QueryRowContext(ctx, `
		SELECT is_active AND COALESCE(submission_deadline > NOW(), false), submission_deadline
		FROM planning_settings WHERE school_year = $1`, schoolYear).Scan(&a.Laeuft, &a.Frist)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return a, fmt.Errorf("GetAbfrage: %w", err)
	}
	return a, nil
}

// GetPlanungsjahr liefert das Schuljahr, für das geplant wird: das der laufenden Abfrage, sonst das
// jüngste, für das je eine gestartet wurde, mindestens aber das laufende Schuljahr. Im Frühjahr ist
// das schon das nächste.
func (s *Store) GetPlanungsjahr(ctx context.Context, laufendes string) (string, error) {
	var jahr string
	err := s.db.QueryRowContext(ctx, `
		SELECT COALESCE(
			(SELECT MAX(school_year) FROM planning_settings WHERE is_active AND submission_deadline > NOW()),
			(SELECT GREATEST($1::text, MAX(school_year)) FROM planning_settings WHERE submission_deadline IS NOT NULL))`,
		laufendes).Scan(&jahr)
	if err != nil {
		return laufendes, fmt.Errorf("GetPlanungsjahr: %w", err)
	}
	return jahr, nil
}
