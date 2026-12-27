// task_update.go – Anträge ändern und Notizen schreiben.
package store

import (
	"cmp"
	"context"
	"database/sql"
	"fmt"

	"github.com/lib/pq"

	"schul-orga/backend/internal/domain"
)

// UpdateTask ändert einen Antrag, über den noch nicht entschieden ist: Angaben, Termin und
// Bestätigungen aus dem Formular. Wer ihn gestellt hat, die Antragsart und der Stand bleiben.
// Die Anhänge sind danach genau anhaenge; die übrigen hängen ab, die Aufräumarbeit löscht sie
// später (CleanupOrphanedAttachments). aenderung sagt, wer was geändert hat, und steht im
// Verlauf, sofern sich etwas ändert (Text nicht leer). stellen: wer mit der Änderung dazukommt oder
// wegfällt (stellenWechseln). Alles in einer Transaktion.
// domain.ErrNotEditable, wenn er entschieden oder archiviert ist, domain.ErrInzwischenAnders, wenn das
// Formular eine frühere Fassung vor sich hatte, domain.ErrAnhangFehlt, wenn einer der Anhänge nicht zu
// haben ist.
func (s *Store) UpdateTask(ctx context.Context, task domain.Task, anhaenge []int, stellen domain.Stellenwechsel, aenderung domain.Ereignis) error {
	aenderung.Art = domain.EreignisGeaendert
	err := s.inTransaktion(ctx, func(tx *sql.Tx) error {
		if err := vorDerEntscheidung(ctx, tx, task.ID); err != nil {
			return err
		}
		if err := inDieserFassung(ctx, tx, task); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE tasks SET title = $1, description = $2, class = $3, due_date = $4, details = $5,
				schedule_matched = $6, compliance_verified = $7
			WHERE id = $8`,
			task.Title, task.Description, task.Class, task.DueDate, task.Details,
			task.ScheduleMatched, task.ComplianceVerified, task.ID); err != nil {
			return err
		}
		if err := anhaengeZuordnen(ctx, tx, task.ID, anhaenge, aenderung.Wer); err != nil {
			return err
		}
		if aenderung.Text != "" {
			if err := protokollieren(ctx, tx, aenderung, task.ID); err != nil {
				return err
			}
		}
		return stellenWechseln(ctx, tx, task.ID, stellen, aenderung.Wer)
	})
	if err != nil {
		return fmt.Errorf("UpdateTask failed: %w", err)
	}
	return nil
}

// inDieserFassung meldet domain.ErrInzwischenAnders, wenn den Antrag jemand geändert hat, seit das
// Formular ihn geladen hat (domain.Task.Fassung).
func inDieserFassung(ctx context.Context, tx *sql.Tx, task domain.Task) error {
	var aktuell bool
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) = $3 FROM task_ereignisse WHERE task_id = $1 AND art = $2`,
		task.ID, domain.EreignisGeaendert, task.Fassung).Scan(&aktuell); err != nil {
		return err
	}
	if !aktuell {
		return domain.ErrInzwischenAnders
	}
	return nil
}

// anhaengeZuordnen: Danach gehören genau die Anhänge ids zum Antrag. Neu dazu kommt nur, was von
// stammt und noch frei ist, sonst domain.ErrAnhangFehlt.
func anhaengeZuordnen(ctx context.Context, tx *sql.Tx, taskID int, ids []int, von string) error {
	if ids == nil {
		ids = []int{}
	}
	if _, err := tx.ExecContext(ctx, `UPDATE attachments SET task_id = NULL WHERE task_id = $1 AND NOT (id = ANY($2))`, taskID, pq.Array(ids)); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE attachments SET task_id = $1
		WHERE id = ANY($2) AND task_id IS NULL AND hochgeladen_von = $3`, taskID, pq.Array(ids), von); err != nil {
		return err
	}
	var fehlt bool
	err := tx.QueryRowContext(ctx, `
		SELECT EXISTS (SELECT 1 FROM unnest($2::int[]) AS gesucht
			WHERE NOT EXISTS (SELECT 1 FROM attachments WHERE id = gesucht AND task_id = $1))`, taskID, pq.Array(ids)).Scan(&fehlt)
	if err == nil && fehlt {
		return domain.ErrAnhangFehlt
	}
	return err
}

// UpdateTaskNotes setzt die internen Notizen. vorher ist der Text, der beim Schreiben dastand; steht
// inzwischen ein anderer da, bleibt er, und es kommt domain.ErrInzwischenAnders.
func (s *Store) UpdateTaskNotes(ctx context.Context, id int, vorher, notes string) error {
	ergebnis, err := s.db.ExecContext(ctx, `
		UPDATE tasks SET internal_notes = $1 WHERE id = $2 AND COALESCE(internal_notes, '') IN ($1, $3)`,
		notes, id, vorher)
	if err != nil {
		return fmt.Errorf("UpdateTaskNotes failed: %w", err)
	}
	if n, err := ergebnis.RowsAffected(); err != nil || n == 0 {
		return cmp.Or(err, domain.ErrInzwischenAnders)
	}
	return nil
}
