// approval_queries.go – Beteiligungen lesen. Geschrieben wird in beteiligung.go, wo jede
// Änderung den Stand des Antrags mitführt.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/util"
)

// approvalSelectFields passt zu scanApproval. Das letzte Feld: Der Mailserver hat die letzte Mail zu
// diesem Antrag an die Person der Stelle endgültig nicht angenommen.
const approvalSelectFields = `id, task_id, role, email, vertretung, status, created_at, expires_at, resolved_at, comment,
	COALESCE((SELECT m.status = 'FAILED_PERMANENT' FROM mail_queue m
		WHERE m.task_id = task_approvals.task_id AND LOWER(m.recipient) = LOWER(task_approvals.email)
		ORDER BY m.id DESC LIMIT 1), FALSE)`

// scanApproval liest eine Beteiligung aus einer Zeile mit approvalSelectFields.
func scanApproval(scanner rowScanner) (domain.TaskApproval, error) {
	var a domain.TaskApproval
	var email, comment sql.NullString
	var expiresAt, resolvedAt sql.NullTime
	if err := scanner.Scan(&a.ID, &a.TaskID, &a.Role, &email, &a.Vertretung, &a.Status, &a.CreatedAt, &expiresAt, &resolvedAt, &comment, &a.MailAbgelehnt); err != nil {
		return a, err
	}
	a.Email = email.String
	a.Comment = comment.String
	if expiresAt.Valid {
		a.ExpiresAt = &expiresAt.Time
	}
	if resolvedAt.Valid {
		a.ResolvedAt = &resolvedAt.Time
	}
	return a, nil
}

// GetTaskApprovals lädt alle Beteiligungen an einem Antrag, die früheste zuerst.
func (s *Store) GetTaskApprovals(ctx context.Context, taskID int) ([]domain.TaskApproval, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT `+approvalSelectFields+`
		FROM task_approvals
		WHERE task_id = $1
		ORDER BY created_at ASC, id ASC`, taskID)
	if err != nil {
		return nil, fmt.Errorf("GetTaskApprovals failed: %w", err)
	}
	defer rows.Close()

	approvals := []domain.TaskApproval{}
	for rows.Next() {
		a, err := scanApproval(rows)
		if err != nil {
			return nil, fmt.Errorf("GetTaskApprovals failed: %w", err)
		}
		approvals = append(approvals, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("GetTaskApprovals failed: %w", err)
	}
	return approvals, nil
}

// GetApprovalByToken lädt die Beteiligung zu einem Link, solange er nicht abgelaufen ist.
func (s *Store) GetApprovalByToken(ctx context.Context, token string) (*domain.TaskApproval, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT `+approvalSelectFields+`
		FROM task_approvals
		WHERE token_hash = $1 AND (expires_at IS NULL OR expires_at > NOW())`, util.HashToken(token))
	a, err := scanApproval(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, sql.ErrNoRows
		}
		return nil, fmt.Errorf("GetApprovalByToken failed: %w", err)
	}
	a.Token = token
	return &a, nil
}
