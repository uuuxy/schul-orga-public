// task_tokens.go – Antrag über den Tracking-Link der Lehrkraft.
//
// Alle Links werden nur als SHA-256-Hash gespeichert; im Klartext gibt es sie nur in der Mail.
// Beim Nachschlagen wird der eingehende Link gehasht. Die Links der beteiligten Stellen stehen
// an ihren Beteiligungen (approval_queries.go).
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/util"
)

// GetTaskByTrackingToken liefert den Antrag zum Link, sql.ErrNoRows, wenn es den Link nicht gibt oder
// der Antrag älter als 90 Tage ist.
func (s *Store) GetTaskByTrackingToken(ctx context.Context, token string) (*domain.Task, error) {
	row := s.db.QueryRowContext(ctx, `
        SELECT `+taskSelectFields+`
		FROM tasks WHERE tracking_token_hash = $1 AND created_at > NOW() - INTERVAL '90 days'
	`, util.HashToken(token))

	task, err := scanTask(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, sql.ErrNoRows
		}
		return nil, fmt.Errorf("GetTaskByTrackingToken failed: %w", err)
	}

	s.detailsLaden(ctx, task)
	return task, nil
}
