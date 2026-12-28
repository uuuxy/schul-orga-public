// qualification_queries.go – Welche Fächer eine Lehrkraft unterrichtet: selbst gewählt (Assistent)
// oder für alle auf einmal aus einer Tabelle.
package store

import (
	"context"
	"database/sql"
	"fmt"

	"schul-orga/backend/internal/domain"

	"github.com/lib/pq"
)

// GetMeineFaecher liefert die Fächer einer Lehrkraft.
func (s *Store) GetMeineFaecher(ctx context.Context, lehrkraft int) ([]domain.Subject, error) {
	return s.faecher(ctx, meineFaecher, lehrkraft)
}

// SetzeMeineFaecher ersetzt die Fächer einer Lehrkraft.
func (s *Store) SetzeMeineFaecher(ctx context.Context, lehrkraft int, faecher []string) error {
	err := s.inTransaktion(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM teacher_qualifications WHERE user_id = $1`, lehrkraft); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `
			INSERT INTO teacher_qualifications (user_id, subject_id)
			SELECT $1, id FROM subjects WHERE id = ANY($2)`, lehrkraft, pq.Array(faecher))
		return err
	})
	if err != nil {
		return fmt.Errorf("SetzeMeineFaecher: %w", err)
	}
	return nil
}

// FaecherImportieren ersetzt die Fächer aller Lehrkräfte, die in der Liste stehen. Die Liste nennt
// Kürzel: Eines, das noch niemand trägt, bekommt eine Zeile ohne Adresse (schreibeLehrkraft). neu nennt
// diese Kürzel, es kann auch ein Tippfehler sein.
func (s *Store) FaecherImportieren(ctx context.Context, liste []domain.Fachzuordnung) (neu []string, err error) {
	kuerzel, faecher := make([]string, len(liste)), make([]string, len(liste))
	for i, z := range liste {
		kuerzel[i], faecher[i] = z.Kuerzel, z.FachID
	}
	err = s.inTransaktion(ctx, func(tx *sql.Tx) error {
		if err := tx.QueryRowContext(ctx, `
			WITH dazu AS (
				INSERT INTO users (kuerzel) SELECT DISTINCT neu.k FROM UNNEST($1::text[]) AS neu(k)
				WHERE NOT EXISTS (SELECT 1 FROM users u WHERE u.kuerzel = neu.k AND u.deleted_at IS NULL)
				RETURNING kuerzel)
			SELECT COALESCE(array_agg(kuerzel ORDER BY kuerzel), '{}') FROM dazu`, pq.Array(kuerzel)).Scan(pq.Array(&neu)); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `
			DELETE FROM teacher_qualifications WHERE user_id IN (
				SELECT id FROM users WHERE deleted_at IS NULL AND kuerzel = ANY($1))`, pq.Array(kuerzel)); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `
			INSERT INTO teacher_qualifications (user_id, subject_id)
			SELECT DISTINCT u.id, f.id FROM UNNEST($1::text[], $2::text[]) AS z(kuerzel, fach)
			JOIN users u ON u.kuerzel = z.kuerzel AND u.deleted_at IS NULL
			JOIN subjects f ON f.id = z.fach`, pq.Array(kuerzel), pq.Array(faecher))
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("FaecherImportieren: %w", err)
	}
	return neu, nil
}
