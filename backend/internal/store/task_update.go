// task_update.go – Anträge ändern und Notizen schreiben.
package store

import (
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
// domain.ErrNotEditable, wenn er entschieden oder archiviert ist, domain.ErrAnhangFehlt, wenn einer
// der Anhänge nicht zu haben ist.
func (s *Store) UpdateTask(ctx context.Context, task domain.Task, anhaenge []int, stellen domain.Stellenwechsel, aenderung domain.Ereignis) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("UpdateTask failed: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	result, err := tx.ExecContext(ctx, `
		UPDATE tasks SET title = $1, description = $2, class = $3, due_date = $4, details = $5,
			schedule_matched = $6, compliance_verified = $7
		WHERE id = $8 AND status = ANY($9) AND archived_at IS NULL`,
		task.Title, task.Description, task.Class, task.DueDate, task.Details,
		task.ScheduleMatched, task.ComplianceVerified, task.ID, pq.Array(domain.VorDerEntscheidung))
	if err != nil {
		return fmt.Errorf("UpdateTask failed: %w", err)
	}
	if n, err := result.RowsAffected(); err != nil || n != 1 {
		return s.nichtKorrigierbar(ctx, task.ID, err)
	}
	if err := anhaengeZuordnen(ctx, tx, task.ID, anhaenge, aenderung.Wer); err != nil {
		return fmt.Errorf("UpdateTask failed: %w", err)
	}
	aenderung.Art = domain.EreignisGeaendert
	if aenderung.Text != "" {
		if err := protokollieren(ctx, tx, aenderung, task.ID); err != nil {
			return fmt.Errorf("UpdateTask failed: %w", err)
		}
	}
	if err := stellenWechseln(ctx, tx, task.ID, stellen, aenderung.Wer); err != nil {
		return fmt.Errorf("UpdateTask failed: %w", err)
	}
	return tx.Commit()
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

// nichtKorrigierbar erklärt, warum sich ein Antrag nicht ändern ließ.
func (s *Store) nichtKorrigierbar(ctx context.Context, id int, err error) error {
	if err != nil {
		return fmt.Errorf("UpdateTask failed: %w", err)
	}
	var gibtEs bool
	if err := s.db.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM tasks WHERE id = $1)", id).Scan(&gibtEs); err != nil {
		return fmt.Errorf("UpdateTask failed: %w", err)
	}
	if !gibtEs {
		return fmt.Errorf("antrag %d existiert nicht: %w", id, sql.ErrNoRows)
	}
	return domain.ErrNotEditable
}

// UpdateTaskNotes setzt interne Notizen.
func (s *Store) UpdateTaskNotes(ctx context.Context, id int, notes string) error {
	_, err := s.db.ExecContext(ctx, `
        UPDATE tasks SET internal_notes = $1 WHERE id = $2
    `, notes, id)
	if err != nil {
		return fmt.Errorf("UpdateTaskNotes failed: %w", err)
	}
	return nil
}
