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
	"time"

	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/util"
)

// GetTaskByTrackingToken gibt eine Aufgabe anhand ihres Tracking-Tokens zurück
func (s *Store) GetTaskByTrackingToken(ctx context.Context, token string) (*domain.Task, error) {
	row := s.db.QueryRowContext(ctx, `
        SELECT `+taskSelectFields+`
		FROM tasks WHERE tracking_token_hash = $1
	`, util.HashToken(token))

	task, err := scanTask(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, sql.ErrNoRows
		}
		return nil, fmt.Errorf("GetTaskByTrackingToken failed: %w", err)
	}

	s.detailsLaden(ctx, task)

	// SECURITY FIX: Ablauf erzwingen (z.B. 90 Tage nach Erstellung)
	if time.Since(task.CreatedAt) > 90*24*time.Hour {
		return nil, errors.New("dieser Tracking-Link ist abgelaufen")
	}

	return task, nil
}
