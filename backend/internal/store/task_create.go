// task_create.go – Aufgaben-Erstellung.
//
// Legt einen Antrag mit Anhängen und den Stellen an, die er von Anfang an braucht.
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

// CreateTaskWithAttachments legt einen Antrag in einer Transaktion an: mit seinen Anhängen und
// den beteiligten Stellen (eigener Parameter, damit nie Beteiligungen aus dem Formular
// übernommen werden). Der Stand folgt danach aus den Beteiligungen (standAusBeteiligungen),
// der Verlauf beginnt mit „eingereicht“ und den Anfragen an die Stellen. Kam dieselbe Einreichung
// schon einmal an, liefert es die Nummer des Antrags von damals und domain.ErrSchonEingereicht.
func (s *Store) CreateTaskWithAttachments(ctx context.Context, t domain.Task, attachmentIDs []int, beteiligte []domain.TaskApproval) (int, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	// Vom Tracking-Link wird nur der Hash gespeichert.
	var trackingHash string
	if t.TrackingToken != "" {
		trackingHash = util.HashToken(t.TrackingToken)
	}

	var id int
	query := `
        INSERT INTO tasks (
            title, description, class, teacher_code, category, requestor_email,
            status, created_at, decision_at, due_date, details,
            schedule_matched, compliance_verified, tracking_token_hash, einreichung
        )
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, NULLIF($15, ''))
        ON CONFLICT (einreichung) DO NOTHING
        RETURNING id`

	err = tx.QueryRowContext(ctx, query,
		t.Title,
		t.Description,
		t.Class,
		t.TeacherCode,
		t.Category,
		t.RequestorEmail,
		t.Status,
		time.Now().UTC(),
		nil,
		t.DueDate,
		t.Details,
		t.ScheduleMatched,
		t.ComplianceVerified,
		trackingHash,
		t.Einreichung,
	).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return schonEingereicht(ctx, tx, t)
	}
	if err != nil {
		return 0, fmt.Errorf("insert task failed: %w", err)
	}

	if err := anhaengeZuordnen(ctx, tx, id, attachmentIDs, t.RequestorEmail); err != nil {
		return 0, fmt.Errorf("link attachments failed: %w", err)
	}

	if err := protokollieren(ctx, tx, domain.Ereignis{Art: domain.EreignisEingereicht, Wer: t.RequestorEmail}, id); err != nil {
		return 0, err
	}
	for _, b := range beteiligte {
		b.TaskID = id
		if err := beteiligen(ctx, tx, b, ""); err != nil {
			return 0, fmt.Errorf("insert approval failed: %w", err)
		}
	}
	if err := standAusBeteiligungen(ctx, tx, id); err != nil {
		return 0, err
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return id, nil
}

// schonEingereicht sucht den Antrag, der mit dieser Einreichung schon ankam; nur den eigenen.
func schonEingereicht(ctx context.Context, tx *sql.Tx, t domain.Task) (int, error) {
	var id int
	err := tx.QueryRowContext(ctx, `SELECT id FROM tasks WHERE einreichung = $1 AND requestor_email = $2`, t.Einreichung, t.RequestorEmail).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("find submitted task failed: %w", err)
	}
	return id, domain.ErrSchonEingereicht
}
