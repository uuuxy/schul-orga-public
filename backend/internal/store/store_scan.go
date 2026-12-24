// store_scan.go – Row-Scanner-Hilfsfunktionen.
//
// Generische Scanner für häufig verwendete Datenbankzeilen.
package store

import (
	"fmt"

	"database/sql"

	"schul-orga/backend/internal/domain"
)

// rowScanner fasst Scan-Methoden für Rows und Row zusammen.
type rowScanner interface {
	Scan(dest ...interface{}) error
}

// scanTask mappt eine Datenbank-Zeile auf ein Task-Objekt.
func scanTask(scanner rowScanner) (*domain.Task, error) {
	var t domain.Task
	var decision sql.NullTime
	var dueDate sql.NullTime
	var details sql.NullString
	var rejectionReason sql.NullString
	var archivedAt sql.NullTime
	var internalNotes sql.NullString
	var scheduleMatched sql.NullBool
	var complianceVerified sql.NullBool

	if err := scanner.Scan(&t.ID, &t.Title, &t.Description, &t.Class, &t.TeacherCode, &t.Category,
		&t.RequestorEmail, &t.Status, &t.CreatedAt, &decision, &dueDate, &details, &rejectionReason, &archivedAt, &internalNotes, &scheduleMatched, &complianceVerified); err != nil {
		return nil, fmt.Errorf("scanTask failed: %w", err)
	}

	if decision.Valid {
		t.DecisionAt = &decision.Time
	}
	if dueDate.Valid {
		t.DueDate = &dueDate.Time
	}
	if details.Valid {
		t.Details = details.String
	}
	if rejectionReason.Valid {
		t.RejectionReason = rejectionReason.String
	}
	if archivedAt.Valid {
		t.ArchivedAt = &archivedAt.Time
	}
	if internalNotes.Valid {
		t.InternalNotes = internalNotes.String
	}
	if scheduleMatched.Valid {
		t.ScheduleMatched = scheduleMatched.Bool
	}
	if complianceVerified.Valid {
		t.ComplianceVerified = complianceVerified.Bool
	}

	// Null-Safety: slices nie nil lassen
	t.Approvals = []domain.TaskApproval{}
	t.Attachments = []domain.Attachment{}

	return &t, nil
}

// scanTasks iteriert über Rows und liefert Tasks als Slice.
func (s *Store) scanTasks(rows *sql.Rows) ([]domain.Task, error) {
	tasks := []domain.Task{}
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, fmt.Errorf("scanTasks failed: %w", err)
		}
		tasks = append(tasks, *task)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("scanTasks failed: %w", err)
	}
	return tasks, nil
}
