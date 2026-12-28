// attachment_queries.go – Datenbankabfragen für Dateianhänge.
//
// Verwaltet Upload-Metadaten und Verknüpfungen zu Aufgaben.
package store

import (
	"context"
	"fmt"
	"time"

	"schul-orga/backend/internal/domain"

	"github.com/lib/pq"
)

// CreateAttachment merkt sich eine hochgeladene Datei. Zu einem Antrag gehört sie erst, wenn er
// abgeschickt ist (anhaengeZuordnen).
func (s *Store) CreateAttachment(ctx context.Context, a domain.Attachment) (int, error) {
	var id int
	err := s.db.QueryRowContext(ctx, `
		INSERT INTO attachments (filename, path, file_type, hochgeladen_von, created_at)
		VALUES ($1, $2, $3, $4, $5) RETURNING id`,
		a.Filename, a.Path, a.FileType, a.Von, time.Now()).Scan(&id)
	return id, err
}

// WartendeAnhaenge zählt, was jemand hochgeladen hat, ohne dass es zu einem Antrag gehört.
func (s *Store) WartendeAnhaenge(ctx context.Context, adresse string) (n int, err error) {
	err = s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM attachments WHERE task_id IS NULL AND hochgeladen_von = $1`, adresse).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("WartendeAnhaenge: %w", err)
	}
	return n, nil
}

// GetAllAttachmentsMap liefert zu jedem dieser Anträge seine Anhänge, mit einer Abfrage für alle.
func (s *Store) GetAllAttachmentsMap(ctx context.Context, taskIDs []int) (map[int][]domain.Attachment, error) {
	if len(taskIDs) == 0 {
		return make(map[int][]domain.Attachment), nil
	}

	query := `
		SELECT id, task_id, filename, path, file_type, created_at
		FROM attachments
		WHERE task_id = ANY($1)
		ORDER BY task_id, created_at ASC
	`

	rows, err := s.db.QueryContext(ctx, query, pq.Array(taskIDs))
	if err != nil {
		return nil, fmt.Errorf("GetAllAttachmentsMap failed: %w", err)
	}
	defer rows.Close()

	result := make(map[int][]domain.Attachment)
	for rows.Next() {
		var a domain.Attachment
		if err := rows.Scan(&a.ID, &a.TaskID, &a.Filename, &a.Path, &a.FileType, &a.CreatedAt); err != nil {
			return nil, fmt.Errorf("GetAllAttachmentsMap failed: %w", err)
		}
		a.URL = fmt.Sprintf("/api/tasks/%d/anhaenge/%d", a.TaskID, a.ID)
		result[a.TaskID] = append(result[a.TaskID], a)
	}
	return result, rows.Err()
}
