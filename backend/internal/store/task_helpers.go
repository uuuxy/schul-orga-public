// task_helpers.go – Hilfsfunktionen für Aufgaben-Operationen.
//
// Gemeinsame Logik für Aufgaben-CRUD (Scan, Konvertierung).
package store

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"

	"schul-orga/backend/internal/domain"

	"golang.org/x/sync/errgroup"
)

// taskSelectFields: diese Spalten liest scanTask, in dieser Reihenfolge.
const taskSelectFields = `
	id, title, description, class, teacher_code, category, requestor_email, status,
	created_at, decision_at, due_date, details, rejection_reason, archived_at, internal_notes,
	schedule_matched, compliance_verified
`

// PopulateTaskDetails lädt zu einer Liste von Anträgen Beteiligungen, Verlauf und Anhänge, je
// eine Abfrage für alle Anträge, parallel.
func (s *Store) PopulateTaskDetails(ctx context.Context, tasks []domain.Task) error {
	if len(tasks) == 0 {
		return nil
	}
	taskIDs := make([]int, len(tasks))
	for i := range tasks {
		taskIDs[i] = tasks[i].ID
	}

	var g errgroup.Group
	var approvalsMap map[int][]domain.TaskApproval
	var verlauf map[int][]domain.Ereignis
	var attachmentsMap map[int][]domain.Attachment
	g.Go(func() (err error) { approvalsMap, err = s.getApprovalsMapForTasks(ctx, taskIDs); return err })
	g.Go(func() (err error) { verlauf, err = s.verlaufFuer(ctx, taskIDs); return err })
	g.Go(func() (err error) { attachmentsMap, err = s.GetAllAttachmentsMap(ctx, taskIDs); return err })
	if err := g.Wait(); err != nil {
		return fmt.Errorf("PopulateTaskDetails failed: %w", err)
	}

	for i := range tasks {
		id := tasks[i].ID
		if apps, ok := approvalsMap[id]; ok {
			tasks[i].Approvals = apps
			tasks[i].PendingApprovals = offeneAntworten(apps)
		}
		tasks[i].Verlauf = verlauf[id]
		domain.VonEintragen(tasks[i].Verlauf, tasks[i].RequestorEmail)
		if atts, ok := attachmentsMap[id]; ok {
			tasks[i].Attachments = atts
		}
	}
	return nil
}

// detailsLaden lädt das Zugehörige eines einzelnen Antrags. Ein Fehler bricht nicht ab: Der
// Antrag soll auch bei einem Teilausfall lesbar bleiben, der Fehler steht im Log.
func (s *Store) detailsLaden(ctx context.Context, task *domain.Task) {
	tasks := []domain.Task{*task}
	if err := s.PopulateTaskDetails(ctx, tasks); err != nil {
		slog.Warn("Zugehöriges eines Antrags nicht geladen", "task_id", task.ID, "error", err)
		return
	}
	*task = tasks[0]
}

// idsAus liest die Nummern aus einer Abfrage mit „RETURNING id“; nimmt das Ergebnis von
// QueryContext unverändert entgegen.
func idsAus(rows *sql.Rows, err error) ([]int, error) {
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := []int{}
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}
