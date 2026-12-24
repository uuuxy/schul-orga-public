// zuteilung_queries.go – Zuteilungen lesen, speichern und löschen.
//
// Eine Zuteilung ist unabhängig vom Wunsch (domain.Zuteilung, Migration 048).
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"schul-orga/backend/internal/domain"
)

// ErrZuteilungFehlt meldet, dass es die Zuteilung nicht (mehr) gibt.
var ErrZuteilungFehlt = errors.New("zuteilung not found")

const zuteilungSpalten = `z.id, z.school_year, z.class_id, z.subject_id, z.user_id,
	u.kuerzel, z.herkunft, z.created_at`

func scanZuteilung(row interface{ Scan(...any) error }) (domain.Zuteilung, error) {
	var z domain.Zuteilung
	err := row.Scan(&z.ID, &z.SchoolYear, &z.ClassID, &z.SubjectID, &z.UserID,
		&z.UserKuerzel, &z.Herkunft, &z.CreatedAt)
	return z, err
}

// GetZuteilungen liefert alle Zuteilungen eines Schuljahres, geordnet nach Klasse und Fach. Verlässt
// eine Lehrkraft das Kollegium, sind ihre Stunden wieder offen.
func (s *Store) GetZuteilungen(ctx context.Context, schoolYear string) ([]domain.Zuteilung, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT `+zuteilungSpalten+`
		FROM zuteilungen z
		JOIN users u ON u.id = z.user_id AND u.deleted_at IS NULL
		WHERE z.school_year = $1
		ORDER BY z.class_id, z.subject_id, u.kuerzel`, schoolYear)
	if err != nil {
		return nil, fmt.Errorf("GetZuteilungen: %w", err)
	}
	defer rows.Close()

	liste := []domain.Zuteilung{}
	for rows.Next() {
		z, scanErr := scanZuteilung(rows)
		if scanErr != nil {
			return nil, fmt.Errorf("GetZuteilungen: %w", scanErr)
		}
		liste = append(liste, z)
	}
	return liste, rows.Err()
}

// SaveZuteilung legt eine Zuteilung an. Gibt es sie schon, gilt die neue Herkunft: Eine
// Zuteilung von Hand macht aus einer vorgeschlagenen eine feste.
func (s *Store) SaveZuteilung(ctx context.Context, z domain.Zuteilung) (domain.Zuteilung, error) {
	row := s.db.QueryRowContext(ctx, `
		WITH z AS (
			INSERT INTO zuteilungen (school_year, class_id, subject_id, user_id, herkunft)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (school_year, class_id, subject_id, user_id)
			DO UPDATE SET herkunft = EXCLUDED.herkunft
			RETURNING *
		)
		SELECT `+zuteilungSpalten+`
		FROM z JOIN users u ON u.id = z.user_id`,
		z.SchoolYear, z.ClassID, z.SubjectID, z.UserID, z.Herkunft)
	saved, err := scanZuteilung(row)
	if err != nil {
		return domain.Zuteilung{}, fmt.Errorf("SaveZuteilung: %w", err)
	}
	return saved, nil
}

// DeleteZuteilung löscht eine Zuteilung und liefert sie zurück, damit die Matrix die
// Zelle kennt. Fehlt sie, kommt ErrZuteilungFehlt.
func (s *Store) DeleteZuteilung(ctx context.Context, id int) (domain.Zuteilung, error) {
	row := s.db.QueryRowContext(ctx, `
		WITH z AS (DELETE FROM zuteilungen WHERE id = $1 RETURNING *)
		SELECT `+zuteilungSpalten+`
		FROM z JOIN users u ON u.id = z.user_id`, id)
	deleted, err := scanZuteilung(row)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Zuteilung{}, ErrZuteilungFehlt
	}
	if err != nil {
		return domain.Zuteilung{}, fmt.Errorf("DeleteZuteilung: %w", err)
	}
	return deleted, nil
}
