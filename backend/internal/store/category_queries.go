// category_queries.go – Datenbankabfragen für Kategorien.
//
// Verwaltet Antragskategorien mit Farben, den Stellen, die ihre Anträge von Anfang an brauchen, und
// ob ihre Anträge Schultermine sind.
package store

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/lib/pq"

	"schul-orga/backend/internal/domain"
)

// CreateCategory legt eine Kategorie an, samt den Stellen, die ihre Anträge von Anfang an brauchen.
func (s *Store) CreateCategory(ctx context.Context, c domain.Category) error {
	err := s.kategorieSchreiben(ctx, c, func(tx *sql.Tx) (int, error) {
		var id int
		err := tx.QueryRowContext(ctx, `
			INSERT INTO categories (name, color, schultermin) VALUES ($1, $2, $3) RETURNING id`,
			c.Name, c.Color, c.Schultermin).Scan(&id)
		return id, err
	})
	if err != nil {
		return fmt.Errorf("CreateCategory failed: %w", duplicateOr(err))
	}
	return nil
}

// UpdateCategory ändert Name, Farbe, Schultermin und, wenn angegeben (nicht nil), die Stellen einer
// Kategorie. Ein neuer Name gilt auch für die gestellten Anträge.
func (s *Store) UpdateCategory(ctx context.Context, c domain.Category) error {
	err := s.kategorieSchreiben(ctx, c, func(tx *sql.Tx) (int, error) {
		var bisher string
		if err := tx.QueryRowContext(ctx, `SELECT name FROM categories WHERE id = $1 FOR UPDATE`, c.ID).Scan(&bisher); err != nil {
			return 0, err
		}
		if bisher != c.Name {
			if domain.HatFormular(bisher) {
				return 0, domain.ErrFesteKategorie
			}
			if _, err := tx.ExecContext(ctx, `UPDATE tasks SET category = $2 WHERE category = $1`, bisher, c.Name); err != nil {
				return 0, err
			}
		}
		_, err := tx.ExecContext(ctx, `
			UPDATE categories SET name = $1, color = $2, schultermin = $3 WHERE id = $4`,
			c.Name, c.Color, c.Schultermin, c.ID)
		return c.ID, err
	})
	if err != nil {
		return fmt.Errorf("UpdateCategory failed: %w", duplicateOr(err))
	}
	return nil
}

// kategorieSchreiben schreibt die Kategorie und ersetzt ihre Stellen, in einer Transaktion. Es
// zählen nur Stellen (art 'stelle'), keine Zweige; Stellen nil lässt die bisherigen stehen.
func (s *Store) kategorieSchreiben(ctx context.Context, c domain.Category, schreiben func(*sql.Tx) (int, error)) error {
	return s.inTransaktion(ctx, func(tx *sql.Tx) error {
		id, err := schreiben(tx)
		if err != nil || c.Stellen == nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "DELETE FROM kategorie_stellen WHERE kategorie_id = $1", id); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `
			INSERT INTO kategorie_stellen (kategorie_id, stelle_id)
			SELECT $1, id FROM departments WHERE id = ANY($2) AND art = 'stelle'`, id, pq.Array(c.Stellen))
		return err
	})
}

// GetCategories gibt alle Kategorien mit ihren Stellen.
func (s *Store) GetCategories(ctx context.Context) ([]domain.Category, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT c.id, c.name, c.color, c.schultermin,
		       COALESCE(array_agg(ks.stelle_id ORDER BY ks.stelle_id) FILTER (WHERE ks.stelle_id IS NOT NULL), '{}')
		FROM categories c LEFT JOIN kategorie_stellen ks ON ks.kategorie_id = c.id
		GROUP BY c.id ORDER BY c.id`)
	if err != nil {
		return nil, fmt.Errorf("GetCategories failed: %w", err)
	}
	defer rows.Close()

	categories := []domain.Category{}
	for rows.Next() {
		var c domain.Category
		var stellen pq.StringArray
		if err := rows.Scan(&c.ID, &c.Name, &c.Color, &c.Schultermin, &stellen); err != nil {
			return nil, fmt.Errorf("GetCategories failed: %w", err)
		}
		c.Stellen, c.EigenesFormular = []string(stellen), domain.HatFormular(c.Name)
		categories = append(categories, c)
	}
	return categories, rows.Err()
}

// StellenFuerKategorie gibt die Stellen, die ein Antrag dieser Kategorie von Anfang an braucht.
func (s *Store) StellenFuerKategorie(ctx context.Context, kategorie string) ([]domain.Department, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT `+departmentFelder+`
		FROM kategorie_stellen ks
		JOIN categories c ON c.id = ks.kategorie_id
		JOIN departments d ON d.id = ks.stelle_id
		WHERE c.name = $1
		ORDER BY d.name`, kategorie)
	if err != nil {
		return nil, fmt.Errorf("StellenFuerKategorie failed: %w", err)
	}
	return departmentsAus(rows)
}

// DeleteCategory löscht eine Kategorie; ohne Treffer sql.ErrNoRows. Wer ein eigenes Formular hat,
// bleibt: Der Assistent fragt danach.
func (s *Store) DeleteCategory(ctx context.Context, id int) error {
	return s.inTransaktion(ctx, func(tx *sql.Tx) error {
		var name string
		if err := tx.QueryRowContext(ctx, `DELETE FROM categories WHERE id = $1 RETURNING name`, id).Scan(&name); err != nil {
			return fmt.Errorf("DeleteCategory: %w", err)
		}
		if domain.HatFormular(name) {
			return domain.ErrFesteKategorie
		}
		return nil
	})
}
