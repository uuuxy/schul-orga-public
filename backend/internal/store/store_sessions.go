// store_sessions.go – Sitzungen. Gespeichert wird von Token und CSRF-Schlüssel nur der Hash.
package store

import (
	"context"
	"fmt"
	"time"

	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/util"
)

// SaveSession merkt sich eine neue Anmeldung.
func (s *Store) SaveSession(ctx context.Context, token, csrfToken, adresse string, ablauf time.Time) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO sessions (token, csrf_token, email, expiry) VALUES ($1, $2, $3, $4)`,
		util.HashToken(token), util.HashToken(csrfToken), adresse, ablauf)
	if err != nil {
		return fmt.Errorf("SaveSession failed: %w", err)
	}
	return nil
}

// GetSession liefert die Sitzung zum Token, sql.ErrNoRows, wenn es sie nicht gibt oder sie
// abgelaufen ist. Die Rolle kommt jedes Mal frisch aus user_roles: Wem sie genommen wurde, der hat
// sie sofort nicht mehr.
func (s *Store) GetSession(ctx context.Context, token string) (domain.Sitzung, error) {
	var sitzung domain.Sitzung
	err := s.db.QueryRowContext(ctx, `
		SELECT s.email, COALESCE(ur.role, $2), s.csrf_token, s.expiry
		FROM sessions s
		LEFT JOIN user_roles ur ON ur.email = s.email
		WHERE s.token = $1 AND s.expiry > NOW()`, util.HashToken(token), domain.RoleTeacher).
		Scan(&sitzung.Adresse, &sitzung.Rolle, &sitzung.CSRFHash, &sitzung.Ablauf)
	return sitzung, err
}

// ExtendSession verschiebt das Ende einer Sitzung.
func (s *Store) ExtendSession(ctx context.Context, token string, ablauf time.Time) error {
	if _, err := s.db.ExecContext(ctx, `UPDATE sessions SET expiry = $2 WHERE token = $1`, util.HashToken(token), ablauf); err != nil {
		return fmt.Errorf("ExtendSession failed: %w", err)
	}
	return nil
}

// DeleteSession beendet eine Sitzung beim Abmelden.
func (s *Store) DeleteSession(ctx context.Context, token string) error {
	if _, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE token = $1`, util.HashToken(token)); err != nil {
		return fmt.Errorf("DeleteSession failed: %w", err)
	}
	return nil
}

// CleanupSessions räumt abgelaufene Sitzungen weg.
func (s *Store) CleanupSessions(ctx context.Context) error {
	if _, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE expiry < NOW()`); err != nil {
		return fmt.Errorf("CleanupSessions failed: %w", err)
	}
	return nil
}
