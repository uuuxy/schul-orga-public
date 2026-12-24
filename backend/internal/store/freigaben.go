// freigaben.go – „Meine Freigaben“: die Anträge, an denen jemand als Stelle beteiligt ist,
// angemeldet mit dem Schulkonto statt über den Link aus der Mail (Schritt 8). Die Beteiligung
// gehört zur Adresse; sie gilt vor und nach der Antwort und läuft nicht ab.
package store

import (
	"context"
	"fmt"

	"github.com/lib/pq"

	"schul-orga/backend/internal/domain"
)

// MeineFreigaben gibt die Anträge, an denen die Adresse beteiligt ist, als Person oder Vertretung
// einer Stelle, je mit ihrer Beteiligung und dem Verlauf: zuerst, worüber noch nicht entschieden ist,
// darin die neuesten Anfragen vorn.
func (s *Store) MeineFreigaben(ctx context.Context, email string, limit int) ([]domain.Freigabe, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT `+approvalSelectFields+`
		FROM task_approvals
		WHERE LOWER(email) = LOWER($1) OR LOWER(vertretung) = LOWER($1)
		ORDER BY EXISTS (SELECT 1 FROM tasks t WHERE t.id = task_id AND t.status = ANY($3) AND t.archived_at IS NULL) DESC,
			created_at DESC, id DESC
		LIMIT $2`, email, limit, pq.Array(domain.VorDerEntscheidung))
	if err != nil {
		return nil, fmt.Errorf("MeineFreigaben failed: %w", err)
	}
	defer rows.Close()
	var beteiligungen []domain.TaskApproval
	for rows.Next() {
		a, err := scanApproval(rows)
		if err != nil {
			return nil, fmt.Errorf("MeineFreigaben failed: %w", err)
		}
		beteiligungen = append(beteiligungen, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("MeineFreigaben failed: %w", err)
	}
	antraege, err := s.antraegeNachID(ctx, beteiligungen)
	if err != nil {
		return nil, fmt.Errorf("MeineFreigaben failed: %w", err)
	}
	freigaben := make([]domain.Freigabe, 0, len(beteiligungen))
	for _, a := range beteiligungen {
		if t, ok := antraege[a.TaskID]; ok {
			freigaben = append(freigaben, domain.Freigabe{Antrag: t, Beteiligung: a})
		}
	}
	return freigaben, nil
}

// antraegeNachID lädt die Anträge zu den Beteiligungen samt Verlauf und Anhängen.
func (s *Store) antraegeNachID(ctx context.Context, beteiligungen []domain.TaskApproval) (map[int]domain.Task, error) {
	ids := make([]int, 0, len(beteiligungen))
	for _, a := range beteiligungen {
		ids = append(ids, a.TaskID)
	}
	rows, err := s.db.QueryContext(ctx, `SELECT `+taskSelectFields+` FROM tasks WHERE id = ANY($1)`, pq.Array(ids))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	tasks, err := s.scanTasks(rows)
	if err != nil {
		return nil, err
	}
	if err := s.PopulateTaskDetails(ctx, tasks); err != nil {
		return nil, err
	}
	nachID := make(map[int]domain.Task, len(tasks))
	for _, t := range tasks {
		nachID[t.ID] = t
	}
	return nachID, nil
}
