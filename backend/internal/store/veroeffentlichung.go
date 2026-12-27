// veroeffentlichung.go – Ist die Planung eines Schuljahres veröffentlicht? Erst dann sehen
// Lehrkräfte ihre Zuteilungen, und Einsatzwünsche lassen sich nicht mehr ändern
// (Tabelle school_years).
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

// Veroeffentliche veröffentlicht die Planung und beendet in derselben Transaktion die Abfrage. Ist sie
// schon veröffentlicht, auch im selben Augenblick, kommt domain.ErrInzwischenAnders: Damit geht eine Mail
// an das Kollegium raus.
func (s *Store) Veroeffentliche(ctx context.Context, schoolYear string) error {
	err := s.inTransaktion(ctx, func(tx *sql.Tx) error {
		ergebnis, err := tx.ExecContext(ctx, `
			INSERT INTO school_years (year, published_at) VALUES ($1, NOW())
			ON CONFLICT (year) DO UPDATE SET published_at = NOW() WHERE school_years.published_at IS NULL`, schoolYear)
		if err != nil {
			return err
		}
		if n, err := ergebnis.RowsAffected(); err != nil || n == 0 {
			return cmp.Or(err, domain.ErrInzwischenAnders)
		}
		_, err = tx.ExecContext(ctx, `UPDATE planning_settings SET is_active = false WHERE school_year = $1`, schoolYear)
		return err
	})
	if err != nil {
		return fmt.Errorf("Veroeffentliche: %w", err)
	}
	return nil
}

// NimmZurueck nimmt die Veröffentlichung zurück. Die Abfrage bleibt beendet.
func (s *Store) NimmZurueck(ctx context.Context, schoolYear string) error {
	if _, err := s.db.ExecContext(ctx,
		`UPDATE school_years SET published_at = NULL WHERE year = $1`, schoolYear); err != nil {
		return fmt.Errorf("NimmZurueck: %w", err)
	}
	return nil
}

// VeroeffentlichtAm liefert den Zeitpunkt der Veröffentlichung, sonst nil.
func (s *Store) VeroeffentlichtAm(ctx context.Context, schoolYear string) (*time.Time, error) {
	var am *time.Time
	err := s.db.QueryRowContext(ctx, `SELECT published_at FROM school_years WHERE year = $1`, schoolYear).Scan(&am)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("VeroeffentlichtAm: %w", err)
	}
	return am, nil
}

// GetVeroeffentlichtesJahr liefert das jüngste veröffentlichte Schuljahr, leer ohne eines.
func (s *Store) GetVeroeffentlichtesJahr(ctx context.Context) (string, error) {
	var jahr string
	err := s.db.QueryRowContext(ctx,
		`SELECT COALESCE(MAX(year), '') FROM school_years WHERE published_at IS NOT NULL`).Scan(&jahr)
	if err != nil {
		return "", fmt.Errorf("GetVeroeffentlichtesJahr: %w", err)
	}
	return jahr, nil
}
