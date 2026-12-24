// role_queries.go – Datenbankabfragen für Benutzerrollen.
//
// Verwaltet, wer welche Rolle hat (Admin, Mitarbeiter, Lehrkraft) und wer sich anmelden darf.
package store

import (
	"context"
	"fmt"
	"strings"

	"github.com/lib/pq"

	"schul-orga/backend/internal/domain"
)

// SyncAdmins trägt die Adressen aus ADMIN_EMAILS als Admins in die Rollen ein. Andere Rollen
// vergibt die Schulleitung unter Einstellungen → Rollen & Rechte; die Stellen (Hausmeister,
// Technik …) sind keine Benutzerrollen, ihre Adressen stehen bei den Abteilungen.
func (s *Store) SyncAdmins(ctx context.Context, adminEmails []string) error {
	adressen := []string{}
	for _, e := range adminEmails {
		if e = strings.ToLower(strings.TrimSpace(e)); e != "" {
			adressen = append(adressen, e)
		}
	}
	if len(adressen) == 0 {
		return nil
	}
	if _, err := s.db.ExecContext(ctx, `
		INSERT INTO user_roles (email, role) SELECT DISTINCT unnest($1::text[]), $2
		ON CONFLICT (email) DO UPDATE SET role = EXCLUDED.role`, pq.Array(adressen), domain.RoleAdmin); err != nil {
		return fmt.Errorf("SyncAdmins failed: %w", err)
	}
	return nil
}

// HatZugang: Anmelden darf sich das Kollegium, wer für eine Abteilung oder Stelle antwortet, auch in
// Vertretung, und wer Anträge bearbeitet oder verwaltet.
func (s *Store) HatZugang(ctx context.Context, email string) (ja bool, err error) {
	err = s.db.QueryRowContext(ctx, `
		SELECT $1 <> '' AND ( -- Abteilungen ohne Person haben eine leere Adresse
		    EXISTS (SELECT 1 FROM users WHERE deleted_at IS NULL AND LOWER(email) = LOWER($1))
		    OR EXISTS (SELECT 1 FROM user_roles WHERE LOWER(email) = LOWER($1) AND role IN ($2, $3))
		    OR EXISTS (SELECT 1 FROM departments WHERE LOWER($1) IN (LOWER(manager_email), LOWER(vertretung_email))))`,
		email, domain.RoleAdmin, domain.RoleStaff).Scan(&ja)
	if err != nil {
		return false, fmt.Errorf("HatZugang: %w", err)
	}
	return ja, nil
}

// GetAllRoles liefert zu jeder Adresse mit einer Rolle diese Rolle.
func (s *Store) GetAllRoles(ctx context.Context) (map[string]string, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT email, role FROM user_roles")
	if err != nil {
		return nil, fmt.Errorf("GetAllRoles failed: %w", err)
	}
	defer rows.Close()

	roles := make(map[string]string)
	for rows.Next() {
		var email, role string
		if err := rows.Scan(&email, &role); err != nil {
			return nil, fmt.Errorf("GetAllRoles failed: %w", err)
		}
		roles[email] = role
	}
	return roles, rows.Err()
}

// UpdateUserRole gibt einer Adresse eine Rolle oder nimmt sie ihr (leere Rolle).
func (s *Store) UpdateUserRole(ctx context.Context, email string, role string) error {
	email = strings.ToLower(strings.TrimSpace(email))
	if role == "" {
		_, err := s.db.ExecContext(ctx, "DELETE FROM user_roles WHERE email = $1", email)
		if err != nil {
			return fmt.Errorf("UpdateUserRole failed: %w", err)
		}
		return nil
	}
	query := `
		INSERT INTO user_roles (email, role) VALUES ($1, $2)
		ON CONFLICT (email) DO UPDATE SET role = $2
	`
	_, err := s.db.ExecContext(ctx, query, email, role)
	if err != nil {
		return fmt.Errorf("UpdateUserRole failed: %w", err)
	}
	return nil
}
