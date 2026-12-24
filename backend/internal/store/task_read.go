// task_read.go – Aufgaben-Leseoperationen.
//
// Liest einzelne Aufgaben und Listen mit Filtern und Paginierung.
package store

import (
	"fmt"
	"strconv"
	"strings"

	"context"
	"database/sql"
	"errors"

	"schul-orga/backend/internal/domain"
)

// fetchTasks führt eine Query aus und reichert die Aufgaben an.
func (s *Store) fetchTasks(ctx context.Context, query string, args ...interface{}) ([]domain.Task, error) {
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("fetchTasks failed: %w", err)
	}
	defer rows.Close()

	tasks, err := s.scanTasks(rows)
	if err != nil {
		return nil, fmt.Errorf("fetchTasks failed: %w", err)
	}

	if err := s.PopulateTaskDetails(ctx, tasks); err != nil {
		return nil, fmt.Errorf("fetchTasks failed: %w", err)
	}

	return tasks, nil
}

// GetTaskByID lädt einen Antrag samt Beteiligungen, Verlauf und Anhängen.
func (s *Store) GetTaskByID(ctx context.Context, id int) (*domain.Task, error) {
	row := s.db.QueryRowContext(ctx, `
        SELECT `+taskSelectFields+`
        FROM tasks WHERE id = $1
    `, id)

	task, err := scanTask(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, sql.ErrNoRows
		}
		return nil, fmt.Errorf("GetTaskByID failed: %w", err)
	}

	s.detailsLaden(ctx, task)
	return task, nil
}

// GetTasksByIDs lädt mehrere Aufgaben anhand ihrer IDs.
func (s *Store) GetTasksByIDs(ctx context.Context, ids []int) ([]domain.Task, error) {
	if len(ids) == 0 {
		return []domain.Task{}, nil
	}

	var placeholdersBuilder strings.Builder
	placeholdersBuilder.Grow(len(ids) * 5)
	args := make([]interface{}, len(ids))
	for i, id := range ids {
		if i > 0 {
			placeholdersBuilder.WriteString(",")
		}
		placeholdersBuilder.WriteString("$")
		placeholdersBuilder.WriteString(strconv.Itoa(i + 1))
		args[i] = id
	}

	query := `
        SELECT ` + taskSelectFields + `
        FROM tasks
        WHERE id IN (` + placeholdersBuilder.String() + `)
    `
	return s.fetchTasks(ctx, query, args...)
}
