// task_requestor.go – Anträge einer Lehrkraft („Meine Anträge").
package store

import (
	"context"
	"fmt"

	"github.com/lib/pq"

	"schul-orga/backend/internal/domain"
)

// GetTasksByRequestor liefert die Anträge, die mit dieser E-Mail-Adresse gestellt wurden: zuerst, worüber
// noch nicht entschieden ist, darin die neuesten vorn. Archivierte gehören dazu: Archivieren räumt die
// Liste der Schulleitung auf, die Lehrkraft soll ihren Antrag trotzdem noch finden. requestor_email setzt
// CreateTask aus der Sitzung, der Abgleich ohne Groß-/Kleinschreibung fängt unterschiedliche
// Schreibweisen derselben Schuladresse ab.
func (s *Store) GetTasksByRequestor(ctx context.Context, email string, limit int) ([]domain.Task, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT `+taskSelectFields+`
		FROM tasks
		WHERE LOWER(requestor_email) = LOWER($1)
		ORDER BY (status = ANY($3) AND archived_at IS NULL) DESC, created_at DESC
		LIMIT $2`, email, limit, pq.Array(domain.VorDerEntscheidung))
	if err != nil {
		return nil, fmt.Errorf("GetTasksByRequestor failed: %w", err)
	}
	defer rows.Close()

	tasks, err := s.scanTasks(rows)
	if err != nil {
		return nil, fmt.Errorf("GetTasksByRequestor failed: %w", err)
	}
	if err := s.PopulateTaskDetails(ctx, tasks); err != nil {
		return nil, fmt.Errorf("GetTasksByRequestor failed: %w", err)
	}
	return tasks, nil
}
