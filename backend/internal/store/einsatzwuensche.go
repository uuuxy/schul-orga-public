// einsatzwuensche.go – Was eine Lehrkraft außer ihren Wünschen in der Matrix angibt:
// Deputat, Reduzierung, Sonstiges und wann sie abgegeben hat.
//
// Eine Zeile je Lehrkraft und Schuljahr. Jede Funktion schreibt nur ihre Spalten; gerechnet wird im
// Paket stunden.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"schul-orga/backend/internal/domain"

	"github.com/lib/pq"
)

const angabenSpalten = `
	e.deputat, COALESCE(e.reduzierung, 0), COALESCE(e.grund, ''), COALESCE(e.klassenleitung, ''),
	COALESCE(e.ags, ''), COALESCE(e.aufsichten, ''), COALESCE(e.stundenplan, ''),
	COALESCE(e.hinweis, ''), e.abgegeben_am`

func angabenZiele(e *domain.Einsatzwuensche) []any {
	return []any{&e.Deputat, &e.Reduzierung, &e.Grund, &e.Klassenleitung,
		&e.AGs, &e.Aufsichten, &e.Stundenplan, &e.Hinweis, &e.AbgegebenAm}
}

// GetMeineEinsatzwuensche liefert die Angaben einer Lehrkraft; ohne Datensatz leere Angaben.
func (s *Store) GetMeineEinsatzwuensche(ctx context.Context, lehrkraft int, schoolYear string) (domain.Einsatzwuensche, error) {
	var e domain.Einsatzwuensche
	err := s.db.QueryRowContext(ctx, `SELECT `+angabenSpalten+`
		FROM einsatzwuensche e WHERE e.user_id = $1 AND e.school_year = $2`, lehrkraft, schoolYear).Scan(angabenZiele(&e)...)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return e, fmt.Errorf("GetMeineEinsatzwuensche: %w", err)
	}
	return e, nil
}

// GetPlanungslehrkraefte liefert das ganze Kollegium nach Kürzel, jede Lehrkraft mit ihren Fächern
// und ihren Angaben zum Schuljahr.
func (s *Store) GetPlanungslehrkraefte(ctx context.Context, schoolYear string) ([]domain.Planungslehrkraft, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT u.id, COALESCE(u.email, ''), u.kuerzel, COALESCE(u.first_name, ''), COALESCE(u.last_name, ''),
		       ARRAY(SELECT f.name FROM teacher_qualifications q JOIN subjects f ON f.id = q.subject_id
		             WHERE q.user_id = u.id ORDER BY f.name),`+angabenSpalten+`
		FROM users u LEFT JOIN einsatzwuensche e ON e.user_id = u.id AND e.school_year = $1
		WHERE u.deleted_at IS NULL
		ORDER BY u.kuerzel`, schoolYear)
	if err != nil {
		return nil, fmt.Errorf("GetPlanungslehrkraefte: %w", err)
	}
	defer rows.Close()
	liste := []domain.Planungslehrkraft{}
	for rows.Next() {
		var l domain.Planungslehrkraft
		ziele := append([]any{&l.ID, &l.Email, &l.Kuerzel, &l.Vorname, &l.Nachname, pq.Array(&l.Faecher)}, angabenZiele(&l.Einsatzwuensche)...)
		if err := rows.Scan(ziele...); err != nil {
			return nil, fmt.Errorf("GetPlanungslehrkraefte: %w", err)
		}
		liste = append(liste, l)
	}
	return liste, rows.Err()
}

// SaveMeineStunden schreibt nur Deputat, Reduzierung und Grund.
func (s *Store) SaveMeineStunden(ctx context.Context, lehrkraft int, schoolYear string, st domain.LehrkraftStunden) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO einsatzwuensche (user_id, school_year, deputat, reduzierung, grund)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (user_id, school_year) DO UPDATE SET
			deputat = EXCLUDED.deputat, reduzierung = EXCLUDED.reduzierung, grund = EXCLUDED.grund`,
		lehrkraft, schoolYear, st.Deputat, st.Reduzierung, st.Grund)
	if err != nil {
		return fmt.Errorf("SaveMeineStunden: %w", err)
	}
	return nil
}

// SaveMeinSonstiges schreibt nur die übrigen Angaben.
func (s *Store) SaveMeinSonstiges(ctx context.Context, lehrkraft int, schoolYear string, so domain.Sonstiges) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO einsatzwuensche (user_id, school_year, klassenleitung, ags, aufsichten, stundenplan, hinweis)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (user_id, school_year) DO UPDATE SET
			klassenleitung = EXCLUDED.klassenleitung, ags = EXCLUDED.ags, aufsichten = EXCLUDED.aufsichten,
			stundenplan = EXCLUDED.stundenplan, hinweis = EXCLUDED.hinweis`,
		lehrkraft, schoolYear, so.Klassenleitung, so.AGs, so.Aufsichten, so.Stundenplan, so.Hinweis)
	if err != nil {
		return fmt.Errorf("SaveMeinSonstiges: %w", err)
	}
	return nil
}

// MarkiereAbgegeben hält fest, wann die Lehrkraft abgegeben hat, und liefert die Zeit.
func (s *Store) MarkiereAbgegeben(ctx context.Context, lehrkraft int, schoolYear string) (time.Time, error) {
	var am time.Time
	err := s.db.QueryRowContext(ctx, `
		INSERT INTO einsatzwuensche (user_id, school_year, abgegeben_am) VALUES ($1, $2, NOW())
		ON CONFLICT (user_id, school_year) DO UPDATE SET abgegeben_am = NOW()
		RETURNING abgegeben_am`, lehrkraft, schoolYear).Scan(&am)
	if err != nil {
		return am, fmt.Errorf("MarkiereAbgegeben: %w", err)
	}
	return am, nil
}

// LoescheAltePlanung löscht Wünsche, Angaben und Zuteilungen aus Schuljahren vor dem genannten.
func (s *Store) LoescheAltePlanung(ctx context.Context, vor string) (int64, error) {
	var zeilen int64
	err := s.inTransaktion(ctx, func(tx *sql.Tx) error {
		for _, loeschen := range []string{
			`DELETE FROM wishes WHERE school_year < $1`,
			`DELETE FROM einsatzwuensche WHERE school_year < $1`,
			`DELETE FROM zuteilungen WHERE school_year < $1`,
		} {
			ergebnis, err := tx.ExecContext(ctx, loeschen, vor)
			if err != nil {
				return fmt.Errorf("LoescheAltePlanung: %w", err)
			}
			n, _ := ergebnis.RowsAffected()
			zeilen += n
		}
		return nil
	})
	return zeilen, err
}
