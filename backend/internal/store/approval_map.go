// approval_map.go – Beteiligungen für viele Anträge auf einmal.
package store

import (
	"context"
	"fmt"

	"github.com/lib/pq"

	"schul-orga/backend/internal/domain"
)

// getApprovalsMapForTasks lädt die Beteiligungen mehrerer Anträge in einer Abfrage.
func (s *Store) getApprovalsMapForTasks(ctx context.Context, taskIDs []int) (map[int][]domain.TaskApproval, error) {
	if len(taskIDs) == 0 {
		return make(map[int][]domain.TaskApproval), nil
	}

	rows, err := s.db.QueryContext(ctx, `
		SELECT `+approvalSelectFields+`
		FROM task_approvals
		WHERE task_id = ANY($1)
		ORDER BY created_at ASC, id ASC`, pq.Array(taskIDs))
	if err != nil {
		return nil, fmt.Errorf("getApprovalsMapForTasks failed: %w", err)
	}
	defer rows.Close()

	approvalsMap := make(map[int][]domain.TaskApproval)
	for rows.Next() {
		a, err := scanApproval(rows)
		if err != nil {
			return nil, fmt.Errorf("getApprovalsMapForTasks failed: %w", err)
		}
		approvalsMap[a.TaskID] = append(approvalsMap[a.TaskID], a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("getApprovalsMapForTasks failed: %w", err)
	}
	return approvalsMap, nil
}
