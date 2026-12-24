// beteiligung.go – Stellen an einem Antrag: Zweigleitung, Hausmeister, Technik …
//
// Jede Stelle ist auf dieselbe Weise beteiligt, als Zeile in task_approvals mit eigenem Link.
// Die Zeilen sind der Stand von jetzt; was wann geschah, steht im Verlauf (ereignisse.go).
// Sie muss zustimmen (PendingApproval, danach Approved oder Rejected, also Einwand) oder
// bekommt den Antrag nur zur Kenntnis (Notified). Den Stand eines unentschiedenen Antrags
// leitet standAusBeteiligungen ab, in derselben Transaktion wie jede Änderung an den
// Beteiligungen. Deshalb ist gleich, in welcher Reihenfolge Stellen angefragt werden und
// antworten.
package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/lib/pq"

	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/util"
)

// sqlAusfuehrer ist *sql.DB oder *sql.Tx.
type sqlAusfuehrer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

// standAusBeteiligungen ist die eine Stelle für den Stand vor der Entscheidung: „In Abstimmung“,
// solange eine Stelle, die zustimmen muss, noch nicht geantwortet hat, sonst „Zur
// Entscheidung“. Ein Einwand ist eine Antwort und geht an die Schulleitung. Entschiedene und
// zurückgezogene Anträge bleiben, wie sie sind. Die Migration 051 wendet dieselbe Regel an.
func standAusBeteiligungen(ctx context.Context, db sqlAusfuehrer, taskIDs ...int) error {
	_, err := db.ExecContext(ctx, `
		UPDATE tasks t SET status = CASE WHEN EXISTS (
			SELECT 1 FROM task_approvals a WHERE a.task_id = t.id AND a.status = $2
		) THEN $2 ELSE $3 END
		WHERE t.id = ANY($1) AND t.status IN ($2, $3)`,
		pq.Array(taskIDs), domain.StatusPendingApproval, domain.StatusOpen)
	if err != nil {
		return fmt.Errorf("standAusBeteiligungen failed: %w", err)
	}
	return nil
}

// offeneAntworten zählt die Stellen, deren Zustimmung noch aussteht.
func offeneAntworten(approvals []domain.TaskApproval) int {
	n := 0
	for _, a := range approvals {
		if a.Status == domain.StatusPendingApproval {
			n++
		}
	}
	return n
}

// mitStand führt eine Änderung an den Beteiligungen eines Antrags aus und leitet danach in
// derselben Transaktion seinen Stand neu ab.
func (s *Store) mitStand(ctx context.Context, aendern func(tx *sql.Tx) (taskID int, err error)) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	taskID, err := aendern(tx)
	if err != nil {
		return err
	}
	if err := standAusBeteiligungen(ctx, tx, taskID); err != nil {
		return err
	}
	return tx.Commit()
}

// beteiligen speichert eine Beteiligung, vom Link nur den Hash, und vermerkt die Anfrage im
// Verlauf.
func beteiligen(ctx context.Context, db sqlAusfuehrer, a domain.TaskApproval, wer string) error {
	createdAt := a.CreatedAt
	if createdAt.IsZero() {
		createdAt = time.Now()
	}
	var tokenHash any
	if a.Token != "" {
		tokenHash = util.HashToken(a.Token)
	}
	_, err := db.ExecContext(ctx, `
		INSERT INTO task_approvals (task_id, role, email, vertretung, status, token_hash, created_at, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		a.TaskID, a.Role, a.Email, a.Vertretung, a.Status, tokenHash, createdAt, a.ExpiresAt)
	if err != nil {
		return err
	}
	return protokollieren(ctx, db, anfrageEreignis(a, wer), a.TaskID)
}

// vorDerEntscheidung sperrt den Antrag bis zum Ende der Transaktion und meldet
// domain.ErrNotEditable, wenn inzwischen entschieden ist: Stellen werden vorher beteiligt und
// entfernt (domain.RechtBeteiligen), danach nähme ihr Link keine Antwort mehr an.
func vorDerEntscheidung(ctx context.Context, tx *sql.Tx, taskID int) error {
	var offen bool
	if err := tx.QueryRowContext(ctx, "SELECT status = ANY($2) FROM tasks WHERE id = $1 FOR UPDATE",
		taskID, pq.Array(domain.VorDerEntscheidung)).Scan(&offen); err != nil {
		return err
	}
	if !offen {
		return domain.ErrNotEditable
	}
	return nil
}

// CreateTaskApproval beteiligt eine weitere Stelle an einem Antrag, nur vor der Entscheidung
// (sonst domain.ErrNotEditable). wer: die Schulleitung, die sie angefragt hat.
func (s *Store) CreateTaskApproval(ctx context.Context, approval domain.TaskApproval, wer string) error {
	err := s.mitStand(ctx, func(tx *sql.Tx) (int, error) {
		if err := vorDerEntscheidung(ctx, tx, approval.TaskID); err != nil {
			return 0, err
		}
		return approval.TaskID, beteiligen(ctx, tx, approval, wer)
	})
	if err != nil {
		return fmt.Errorf("CreateTaskApproval failed: %w", err)
	}
	return nil
}

// DeleteTaskApproval nimmt eine Stelle aus dem Antrag, nur vor der Entscheidung (sonst
// domain.ErrNotEditable). Ihr Link verfällt, ihre Anfrage und Antwort bleiben im Verlauf. wer:
// die Schulleitung.
func (s *Store) DeleteTaskApproval(ctx context.Context, taskID int, role, wer string) error {
	err := s.mitStand(ctx, func(tx *sql.Tx) (int, error) {
		if err := vorDerEntscheidung(ctx, tx, taskID); err != nil {
			return 0, err
		}
		entfernt, err := idsAus(tx.QueryContext(ctx,
			"DELETE FROM task_approvals WHERE task_id = $1 AND role = $2 RETURNING id", taskID, role))
		if err != nil || len(entfernt) == 0 {
			return taskID, err
		}
		return taskID, protokollieren(ctx, tx, domain.Ereignis{Art: domain.EreignisStelleEntfernt, Stelle: role, Wer: wer}, taskID)
	})
	if err != nil {
		return fmt.Errorf("DeleteTaskApproval failed: %w", err)
	}
	return nil
}

// anfragenNachziehen richtet die offenen Anfragen einer Stelle nach den Einstellungen. Eine neue Person
// wird neu angefragt, mit eigener Mail und eigenem Link, der alte Link gilt nicht mehr. Eine neue
// Vertretung findet sie unter „Meine Freigaben“. Was schon beantwortet oder entschieden ist, bleibt.
func anfragenNachziehen(ctx context.Context, tx *sql.Tx, d domain.Department, wer string) error {
	const offene = `
		WITH offen AS (SELECT id FROM tasks WHERE status = ANY($1) ORDER BY id FOR UPDATE)
		UPDATE task_approvals a SET vertretung = $4`
	for _, stand := range []domain.TaskStatus{domain.StatusPendingApproval, domain.StatusNotified} {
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
