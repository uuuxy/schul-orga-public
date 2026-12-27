// neue_adresse.go – Eine Lehrkraft bekommt eine neue Adresse, etwa nach einer Heirat, und bleibt
// dieselbe Person.
package store

import (
	"context"
	"database/sql"
	"fmt"

	"schul-orga/backend/internal/domain"
)

// umzugDerAdresse: alles, was an einer Adresse hängt ($1), gehört danach zur neuen ($2). Wünsche,
// Zuteilungen und Fächer hängen an der Lehrkraft selbst. Die Abteilungen kommen vor
// den Anträgen, wie bei einer neuen Person (UpdateDepartment), sonst warten beide aufeinander.
var umzugDerAdresse = []string{
	`UPDATE users SET email = $2 WHERE email = $1 AND deleted_at IS NULL`,
	`UPDATE departments SET manager_email = $2 WHERE LOWER(manager_email) = $1`,
	`UPDATE departments SET vertretung_email = $2 WHERE LOWER(vertretung_email) = $1`,
	`UPDATE tasks SET requestor_email = $2 WHERE LOWER(requestor_email) = $1`,
	`UPDATE task_ereignisse SET wer = $2 WHERE LOWER(wer) = $1`,
	`UPDATE task_approvals SET email = $2 WHERE LOWER(email) = $1`,
	`UPDATE task_approvals SET vertretung = $2 WHERE LOWER(vertretung) = $1`,
	`UPDATE attachments SET hochgeladen_von = $2 WHERE LOWER(hochgeladen_von) = $1`,
	`UPDATE sessions SET email = $2 WHERE LOWER(email) = $1`,
	`INSERT INTO user_roles (email, role) SELECT $2, role FROM user_roles WHERE email = $1 ON CONFLICT (email) DO NOTHING`,
	`DELETE FROM user_roles WHERE email = $1 AND email <> $2`,
}

// adresseUmziehen gibt der Lehrkraft id die Adresse neu. Gibt es sie nicht mehr, sql.ErrNoRows; gehört
// die Adresse schon einer anderen, domain.ErrAdresseVergeben.
func adresseUmziehen(ctx context.Context, tx *sql.Tx, id int, neu string) error {
	var alt string
	if err := tx.QueryRowContext(ctx, `
		SELECT COALESCE(email, '') FROM users WHERE id = $1 AND deleted_at IS NULL FOR UPDATE`, id).Scan(&alt); err != nil {
		return fmt.Errorf("adresseUmziehen: %w", err)
	}
	if alt == "" || alt == neu {
		return nil
	}
	var vergeben bool
	if err := tx.QueryRowContext(ctx, `
		SELECT EXISTS (SELECT 1 FROM users WHERE email = $1 AND deleted_at IS NULL)`, neu).Scan(&vergeben); err != nil {
		return fmt.Errorf("adresseUmziehen: %w", err)
	}
	if vergeben {
		return domain.ErrAdresseVergeben
	}
	for _, schritt := range umzugDerAdresse {
		if _, err := tx.ExecContext(ctx, schritt, alt, neu); err != nil {
			return fmt.Errorf("adresseUmziehen: %w", err)
		}
	}
	return nil
}
