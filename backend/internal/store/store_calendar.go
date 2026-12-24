// store_calendar.go – was der Schulkalender noch nicht weiß, für den wöchentlichen Export.
//
// calendar_exported_at heißt: So steht der Termin im Schulkalender.
package store

import (
	"context"
	"fmt"

	"schul-orga/backend/internal/domain"

	"github.com/lib/pq"
)

// SchultermineFuerExport gibt die genehmigten Schultermine, die noch in keinem Export waren oder
// seitdem neu entschieden sind, und die Termine, die im Schulkalender stehen, aber nicht mehr
// genehmigt sind. Ob ein Antrag schon im Archiv liegt, spielt keine Rolle.
func (s *Store) SchultermineFuerExport(ctx context.Context) ([]domain.Task, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT `+taskSelectFields+` FROM tasks
		WHERE due_date IS NOT NULL AND (
			(status = $1 AND category IN (SELECT name FROM categories WHERE schultermin)
				AND (calendar_exported_at IS NULL OR calendar_exported_at < decision_at))
			OR (status <> $1 AND calendar_exported_at IS NOT NULL))
		ORDER BY due_date, id`, domain.StatusApproved)
	if err != nil {
		return nil, fmt.Errorf("SchultermineFuerExport failed: %w", err)
	}
	defer rows.Close()
	return s.scanTasks(rows)
}

// MerkeExport hält fest, dass diese Termine im Schulkalender stehen, die nicht mehr genehmigten
// unter ihnen, dass sie dort gelöscht sind.
func (s *Store) MerkeExport(ctx context.Context, ids []int) error {
	_, err := s.db.ExecContext(ctx,
		"UPDATE tasks SET calendar_exported_at = CASE WHEN status = $1 THEN CURRENT_TIMESTAMP END WHERE id = ANY($2)",
		domain.StatusApproved, pq.Array(ids))
	if err != nil {
		return fmt.Errorf("MerkeExport failed: %w", err)
	}
	return nil
}
