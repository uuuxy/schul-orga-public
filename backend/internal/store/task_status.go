// task_status.go – Statuswechsel von Anträgen: Die Schulleitung entscheidet oder öffnet wieder, die
// Lehrkraft zieht zurück.
//
// Eine Stelle ändert den Status und schreibt den Verlauf (statusSetzen). Einzeln und gesammelt
// rufen sie auf und unterscheiden sich nur darin, was sie aus „nichts geändert“ machen: Einzeln
// ist das ein Fehler mit Grund, gesammelt fällt der Antrag heraus. Einen zurückgezogenen Antrag
// ändert niemand mehr.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/lib/pq"

	"schul-orga/backend/internal/domain"
)

// buildStatusUpdateFields: wann entschieden wurde und mit welcher Begründung abgelehnt; wieder geöffnet ist beides leer.
func buildStatusUpdateFields(status domain.TaskStatus, reason string) (interface{}, interface{}) {
	trimmedReason := strings.TrimSpace(reason)

	var decision interface{}
	if status == domain.StatusOpen {
		decision = nil
	} else {
		decision = time.Now().UTC()
	}

	var rejection interface{}
	if status == domain.StatusRejected && trimmedReason != "" {
		rejection = trimmedReason
	} else {
		rejection = nil
	}

	return decision, rejection
}

// UpdateTaskStatus ändert den Status eines Antrags. Bleibt er unverändert, sagt der Fehler
// warum (keinStatuswechsel). wer: die Schulleitung, beim Zurückziehen die Lehrkraft; dass sie das
// darf, prüft die Schnittstelle (domain.RechteAmAntrag).
func (s *Store) UpdateTaskStatus(ctx context.Context, id int, status domain.TaskStatus, reason, wer string) error {
	geaendert, err := s.statusSetzen(ctx, []int{id}, status, reason, wer)
	if err != nil {
		return fmt.Errorf("UpdateTaskStatus failed: %w", err)
	}
	if len(geaendert) == 0 {
		return s.keinStatuswechsel(ctx, id, status)
	}
	return nil
}

// UpdateTasksStatus ändert den Status mehrerer Anträge und liefert, welche sich geändert haben.
func (s *Store) UpdateTasksStatus(ctx context.Context, ids []int, status domain.TaskStatus, reason, wer string) ([]int, error) {
	if len(ids) == 0 {
		return []int{}, nil
	}
	geaendert, err := s.statusSetzen(ctx, ids, status, reason, wer)
	if err != nil {
		return nil, fmt.Errorf("UpdateTasksStatus failed: %w", err)
	}
	return geaendert, nil
}

// statusWechsel: woher ein Antrag in den neuen Status wechseln kann und was im Verlauf steht.
// Wieder geöffnet wird nur Entschiedenes, zurückgezogen nur, worüber noch nicht entschieden ist.
var statusWechsel = map[domain.TaskStatus]struct {
	von []domain.TaskStatus
	art domain.EreignisArt
}{
	domain.StatusApproved:  {[]domain.TaskStatus{domain.StatusOpen, domain.StatusPendingApproval, domain.StatusRejected}, domain.EreignisGenehmigt},
	domain.StatusRejected:  {[]domain.TaskStatus{domain.StatusOpen, domain.StatusPendingApproval, domain.StatusApproved}, domain.EreignisAbgelehnt},
	domain.StatusOpen:      {domain.Entschieden, domain.EreignisWiederGeoeffnet},
	domain.StatusWithdrawn: {domain.VorDerEntscheidung, domain.EreignisZurueckgezogen},
}

// statusSetzen ist die eine Stelle für Statuswechsel: Sie ändert nur, was sich wirklich ändert,
// und schreibt dafür das Ereignis in den Verlauf. Wiederöffnen lässt die Beteiligungen stehen;
// welcher Stand danach gilt, folgt aus ihnen. Zurückgezogenes liegt gleich im Archiv; die Links der
// Stellen gelten weiter und zeigen es ihnen.
func (s *Store) statusSetzen(ctx context.Context, ids []int, status domain.TaskStatus, reason, wer string) ([]int, error) {
	wechsel, ok := statusWechsel[status]
	if !ok {
		return nil, fmt.Errorf("unbekannter Statuswechsel nach %q", status)
	}
	decision, rejectionReason := buildStatusUpdateFields(status, reason)
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	geaendert, err := idsAus(tx.QueryContext(ctx,
		`UPDATE tasks SET status = $1, decision_at = $2, rejection_reason = $3,
			archived_at = CASE WHEN $6 THEN NOW() ELSE archived_at END
		WHERE id = ANY($4) AND status = ANY($5) RETURNING id`,
		status, decision, rejectionReason, pq.Array(ids), pq.Array(wechsel.von), status == domain.StatusWithdrawn))
	if err != nil {
		return nil, err
	}
	e := domain.Ereignis{Art: wechsel.art, Text: strings.TrimSpace(reason), Wer: wer}
	if status == domain.StatusOpen {
		e.Text = ""
	}
	if err := protokollieren(ctx, tx, e, geaendert...); err != nil {
		return nil, err
	}
	if status == domain.StatusOpen && len(geaendert) > 0 {
		if err := standAusBeteiligungen(ctx, tx, geaendert...); err != nil {
			return nil, err
		}
	}
	return geaendert, tx.Commit()
}

// keinStatuswechsel erklärt, warum sich ein Antrag nicht geändert hat: domain.ErrUnveraendert,
// wenn er schon so dasteht, etwa nach einem doppelten Klick.
func (s *Store) keinStatuswechsel(ctx context.Context, id int, ziel domain.TaskStatus) error {
	var status domain.TaskStatus
	err := s.db.QueryRowContext(ctx, "SELECT status FROM tasks WHERE id = $1", id).Scan(&status)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return fmt.Errorf("antrag %d existiert nicht: %w", id, sql.ErrNoRows)
	case err != nil:
		return fmt.Errorf("UpdateTaskStatus failed: %w", err)
	case status == domain.StatusWithdrawn:
		return domain.ErrWithdrawn
	case status == ziel, ziel == domain.StatusOpen && status == domain.StatusPendingApproval:
		return domain.ErrUnveraendert
	case ziel == domain.StatusWithdrawn:
		return domain.ErrNotEditable
	}
	return fmt.Errorf("status von antrag %d blieb unverändert", id)
}
