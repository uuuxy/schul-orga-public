// task_search.go – Volltextsuche für Aufgaben.
//
// Implementiert die serverseitige Suche über Titel, Beschreibung und Klasse.
package store

import (
	"fmt"

	"context"

	"schul-orga/backend/internal/domain"
)

// Aufgabensuche und Paginierungs-Operationen
// Diese Datei enthält Such- und Filteroperationen für Aufgaben.

// FindSimilarTasks findet, was die Klassen eines neuen Antrags um den Termin herum schon vorhaben:
// alles am selben Tag, und wenn er ein Schultermin ist (Ausflug, Veranstaltung), auch die anderen
// Schultermine der Woche davor und danach. Abgelehntes und Zurückgezogenes zählt nicht.
func (s *Store) FindSimilarTasks(ctx context.Context, task domain.Task) ([]domain.Task, error) {
	if task.Class == "" || task.DueDate == nil {
		return []domain.Task{}, nil
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT `+taskSelectFields+`
		FROM tasks
		WHERE string_to_array(UPPER(class), ', ') && string_to_array(UPPER($1), ', ')
			AND status NOT IN ($2, $3)
			AND (due_date = $4::date OR (
				due_date BETWEEN $4::date - 7 AND $4::date + 7
				AND EXISTS (SELECT 1 FROM categories WHERE name = $5 AND schultermin)
				AND category IN (SELECT name FROM categories WHERE schultermin)))
		ORDER BY due_date, id`,
		task.Class, domain.StatusRejected, domain.StatusWithdrawn, task.DueDate, task.Category)
	if err != nil {
		return nil, fmt.Errorf("FindSimilarTasks failed: %w", err)
	}
	defer rows.Close()

	return s.scanTasks(rows)
}

// GetTasksPaginated gibt paginierte Aufgaben mit Filterung zurück.
func (s *Store) GetTasksPaginated(ctx context.Context, filter domain.TaskFilter, page, limit int) (*domain.PaginatedTasks, error) {
	whereSQL, args := buildTaskFilterSQL(filter)

	// 1) Gesamtzahl zählen
	var totalItems int
	if filter.SkipCounts {
		totalItems = -1 // Indicate that counts were skipped
	} else {
		err := s.db.QueryRowContext(ctx, countTasksQuery(whereSQL), args...).Scan(&totalItems)
		if err != nil {
			return nil, fmt.Errorf("GetTasksPaginated failed: %w", err)
		}
	}

	meta, offset := paginationMeta(totalItems, page, limit)
	orderBy := buildTaskOrderSQL(filter)
	selectQuery := selectTasksQuery(whereSQL, orderBy, len(args))

	queryArgs := append(args, meta.PerPage, offset)

	rows, err := s.db.QueryContext(ctx, selectQuery, queryArgs...)
	if err != nil {
		return nil, fmt.Errorf("GetTasksPaginated failed: %w", err)
	}
	defer rows.Close()

	tasks, err := s.scanTasks(rows)
	if err != nil {
		return nil, fmt.Errorf("GetTasksPaginated failed: %w", err)
	}

	if err := s.PopulateTaskDetails(ctx, tasks); err != nil {
		return nil, fmt.Errorf("GetTasksPaginated failed: %w", err)
	}

	return &domain.PaginatedTasks{
		Data: tasks,
		Meta: meta,
	}, nil
}

// ZaehlerAlle und ZaehlerArchiv sind die Schlüssel der beiden Summen in GetTaskCounts.
const (
	ZaehlerAlle   = "All"
	ZaehlerArchiv = "Archiv"
)

// GetTaskCounts zählt die laufenden Anträge je Status, alle zusammen und die im Archiv.
func (s *Store) GetTaskCounts(ctx context.Context) (map[string]int, error) {
	counts := map[string]int{
		ZaehlerAlle: 0, ZaehlerArchiv: 0,
		string(domain.StatusOpen): 0, string(domain.StatusPendingApproval): 0,
		string(domain.StatusApproved): 0, string(domain.StatusRejected): 0,
	}
	rows, err := s.db.QueryContext(ctx, "SELECT status, archived_at IS NOT NULL, COUNT(*) FROM tasks GROUP BY 1, 2")
	if err != nil {
		return nil, fmt.Errorf("GetTaskCounts failed: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var status string
		var archiviert bool
		var anzahl int
		if err := rows.Scan(&status, &archiviert, &anzahl); err != nil {
			return nil, fmt.Errorf("GetTaskCounts failed: %w", err)
		}
		if archiviert {
			counts[ZaehlerArchiv] += anzahl
			continue
		}
		counts[status] += anzahl
		counts[ZaehlerAlle] += anzahl
	}
	return counts, rows.Err()
}
