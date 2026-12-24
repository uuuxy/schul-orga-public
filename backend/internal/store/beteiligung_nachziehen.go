// beteiligung_nachziehen.go – Die Stellen an einem Antrag folgen, wenn sich etwas ändert: der Antrag
// selbst (eine andere Klasse) oder die Einstellungen (eine andere Person).
package store

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/lib/pq"

	"schul-orga/backend/internal/domain"
)

// stellenWechseln nimmt die Stellen heraus, die ein geänderter Antrag nicht mehr braucht, fragt die neuen
// an und leitet den Stand neu ab. Wer schon geantwortet hat, bleibt mit seiner Antwort beteiligt.
func stellenWechseln(ctx context.Context, tx *sql.Tx, taskID int, w domain.Stellenwechsel, wer string) error {
	for _, rolle := range w.Weg {
		if err := herausnehmen(ctx, tx, taskID, rolle, wer, true); err != nil {
			return err
		}
	}
	for _, b := range w.Dazu {
		if err := beteiligen(ctx, tx, b, wer); err != nil {
			return err
		}
	}
	return standAusBeteiligungen(ctx, tx, taskID)
}

// anfragenNachziehen richtet die offenen Anfragen einer Stelle nach den Einstellungen. Eine neue Person
// wird neu angefragt, mit eigener Mail und eigenem Link, der alte Link gilt nicht mehr. Eine neue
// Vertretung findet sie unter „Meine Freigaben“. Was schon beantwortet oder entschieden ist, bleibt.
func anfragenNachziehen(ctx context.Context, tx *sql.Tx, d domain.Department, wer string) error {
	const offene = `
		WITH offen AS (SELECT id FROM tasks WHERE status = ANY($1) ORDER BY id FOR UPDATE)
		UPDATE task_approvals a SET vertretung = $4`
	for _, stand := range domain.OhneAntwort {
		antraege, err := idsAus(tx.QueryContext(ctx, offene+`, email = $5, token_hash = NULL,
			created_at = NOW(), expires_at = NOW() + (a.expires_at - a.created_at)
			FROM offen WHERE a.task_id = offen.id AND a.role = $2 AND a.status = $3
				AND LOWER(COALESCE(a.email, '')) <> LOWER($5)
			RETURNING a.task_id`, pq.Array(domain.VorDerEntscheidung), d.Rolle(), stand, d.Vertretung, d.ManagerEmail))
		if err != nil {
			return fmt.Errorf("anfragenNachziehen: %w", err)
		}
		if _, err := tx.ExecContext(ctx, offene+`
			FROM offen WHERE a.task_id = offen.id AND a.role = $2 AND a.status = $3 AND a.vertretung <> $4`,
			pq.Array(domain.VorDerEntscheidung), d.Rolle(), stand, d.Vertretung); err != nil {
			return fmt.Errorf("anfragenNachziehen: %w", err)
		}
		anfrage := anfrageEreignis(domain.TaskApproval{Role: d.Rolle(), Status: stand}, wer)
		if err := protokollieren(ctx, tx, anfrage, antraege...); err != nil {
			return err
		}
	}
	return nil
}
