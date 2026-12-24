// antwort.go – Die Antwort einer Stelle: zustimmen oder Einwand, bis zur Entscheidung, auch
// noch einmal anders. Jede Antwort steht im Verlauf; den Stand leitet mitStand ab.
package store

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/lib/pq"

	"schul-orga/backend/internal/domain"
)

// AntwortZurBeteiligung hält die Antwort einer Stelle fest. Dass es ihre eigene Beteiligung ist,
// weiß die Schnittstelle (domain.RechtAntworten, oder sie hat den Link aus der Mail). Hier zählt
// nur noch, dass der Stand die Antwort zulässt, dieselben Phasen wie dort: sonst sql.ErrNoRows,
// domain.ErrUnveraendert bei derselben Antwort. wer: wer angemeldet antwortet, Person oder
// Vertretung; leer über den Link, im Verlauf steht dann die Person der Stelle.
func (s *Store) AntwortZurBeteiligung(ctx context.Context, beteiligungID int, status domain.TaskStatus, comment, wer string) error {
	err := s.mitStand(ctx, func(tx *sql.Tx) (int, error) {
		var taskID int
		var bisher domain.TaskStatus
		var bisherigerKommentar string
		antwort := domain.Ereignis{Art: domain.EreignisZugestimmt, Text: comment}
		if status == domain.StatusRejected {
			antwort.Art = domain.EreignisEinwand
		}
		err := tx.QueryRowContext(ctx, `
			SELECT a.task_id, a.role, COALESCE(NULLIF($4, ''), a.email, ''), a.status, COALESCE(a.comment, '')
			FROM task_approvals a JOIN tasks t ON t.id = a.task_id
			WHERE a.id = $3 AND a.status = ANY($1) AND t.status = ANY($2) FOR UPDATE`,
			pq.Array(domain.ZustimmungNoetig), pq.Array(domain.VorDerEntscheidung), beteiligungID, wer).
			Scan(&taskID, &antwort.Stelle, &antwort.Wer, &bisher, &bisherigerKommentar)
		if err != nil {
			return 0, err
		}
		if bisher == status && bisherigerKommentar == comment {
			return 0, domain.ErrUnveraendert
		}
		if _, err := tx.ExecContext(ctx,
			"UPDATE task_approvals SET status = $1, resolved_at = NOW(), comment = $2 WHERE id = $3",
			status, comment, beteiligungID); err != nil {
			return 0, err
		}
		return taskID, protokollieren(ctx, tx, antwort, taskID)
	})
	if err != nil {
		return fmt.Errorf("AntwortZurBeteiligung: %w", err)
	}
	return nil
}
