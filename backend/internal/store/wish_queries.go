// wish_queries.go – Die Wünsche in der Matrix: eine Lehrkraft möchte ein Fach in einer Klasse.
package store

import (
	"context"
	"database/sql"
	"fmt"

	"schul-orga/backend/internal/domain"
)

const wunschSpalten = `w.id, w.user_id, u.kuerzel, w.class_id, w.subject_id, w.priority, w.school_year`

func scanWunsch(scan func(...any) error) (w domain.Wish, err error) {
	err = scan(&w.ID, &w.UserID, &w.UserKuerzel, &w.ClassID, &w.SubjectID, &w.Priority, &w.SchoolYear)
	return w, err
}

// GetWishes liefert die Wünsche des Kollegiums für ein Schuljahr.
func (s *Store) GetWishes(ctx context.Context, schoolYear string) ([]domain.Wish, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT `+wunschSpalten+`
		FROM wishes w JOIN users u ON u.id = w.user_id AND u.deleted_at IS NULL
		WHERE w.school_year = $1
		ORDER BY w.created_at, w.id`, schoolYear)
	if err != nil {
		return nil, fmt.Errorf("GetWishes: %w", err)
	}
	defer rows.Close()
	wuensche := []domain.Wish{}
	for rows.Next() {
		w, err := scanWunsch(rows.Scan)
		if err != nil {
			return nil, fmt.Errorf("GetWishes: %w", err)
		}
		wuensche = append(wuensche, w)
	}
	return wuensche, rows.Err()
}

// SaveWish trägt einen Wunsch ein; gibt es ihn in der Zelle schon, bekommt er die neue Stufe.
func (s *Store) SaveWish(ctx context.Context, wunsch domain.Wish) (domain.Wish, error) {
	w, err := scanWunsch(s.db.QueryRowContext(ctx, `
		WITH w AS (
			INSERT INTO wishes (user_id, class_id, subject_id, school_year, priority) VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (user_id, class_id, subject_id, school_year) DO UPDATE SET priority = EXCLUDED.priority
			RETURNING *)
		SELECT `+wunschSpalten+` FROM w JOIN users u ON u.id = w.user_id`,
		wunsch.UserID, wunsch.ClassID, wunsch.SubjectID, wunsch.SchoolYear, wunsch.Priority).Scan)
	if err != nil {
		return w, fmt.Errorf("SaveWish: %w", err)
	}
	return w, nil
}

// DeleteWish löscht einen Wunsch der Lehrkraft in diesem Schuljahr; ohne Treffer sql.ErrNoRows.
func (s *Store) DeleteWish(ctx context.Context, id, lehrkraft int, schoolYear string) error {
	ergebnis, err := s.db.ExecContext(ctx,
		`DELETE FROM wishes WHERE id = $1 AND user_id = $2 AND school_year = $3`, id, lehrkraft, schoolYear)
	if err != nil {
		return fmt.Errorf("DeleteWish: %w", err)
	}
	if n, _ := ergebnis.RowsAffected(); n == 0 {
		return sql.ErrNoRows
	}
	return nil
}
