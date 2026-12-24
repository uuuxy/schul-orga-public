// archivieren.go – Anträge ins Archiv legen, von Hand und automatisch.
//
// Archivieren lässt sich nur Entschiedenes (genehmigt oder abgelehnt), das noch nicht im Archiv
// liegt, wie domain.RechtArchivieren; der Stand wird hier für beide Wege abgesichert.
// Zurückgezogenes legt statusSetzen selbst ab. Gelöscht wird Altes in aufraeumen.go.
package store

import (
	"cmp"
	"context"
	"database/sql"
	"fmt"
	"time"

	"schul-orga/backend/internal/domain"

	"github.com/lib/pq"
)

var archivierbareStatus = pq.Array(domain.Entschieden)

// ArchiveTask legt einen entschiedenen Antrag ins Archiv. false heißt: Es gibt ihn nicht, er ist
// nicht entschieden oder liegt schon im Archiv.
func (s *Store) ArchiveTask(ctx context.Context, id int) (bool, error) {
	res, err := s.db.ExecContext(ctx,
		"UPDATE tasks SET archived_at = $1 WHERE id = $2 AND archived_at IS NULL AND status = ANY($3)",
		time.Now(), id, archivierbareStatus)
	if err != nil {
		return false, fmt.Errorf("ArchiveTask failed: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("ArchiveTask failed: %w", err)
	}
	return n == 1, nil
}

// UnarchiveTask holt einen Antrag wieder heraus; sql.ErrNoRows, wenn er nicht im Archiv liegt.
// Zurückgezogenes bleibt dort: Die Lehrkraft hat den Antrag zurückgenommen.
func (s *Store) UnarchiveTask(ctx context.Context, id int) error {
	res, err := s.db.ExecContext(ctx,
		"UPDATE tasks SET archived_at = NULL WHERE id = $1 AND archived_at IS NOT NULL AND status <> $2", id, domain.StatusWithdrawn)
	if err != nil {
		return fmt.Errorf("UnarchiveTask failed: %w", err)
	}
	if n, err := res.RowsAffected(); err != nil || n == 0 {
		return cmp.Or(err, sql.ErrNoRows)
	}
	return nil
}

// ArchiveTasks legt die entschiedenen unter den Anträgen ins Archiv und liefert, welche es waren.
func (s *Store) ArchiveTasks(ctx context.Context, ids []int) ([]int, error) {
	if len(ids) == 0 {
		return []int{}, nil
	}
	archiviert, err := idsAus(s.db.QueryContext(ctx,
		"UPDATE tasks SET archived_at = $1 WHERE id = ANY($2) AND archived_at IS NULL AND status = ANY($3) RETURNING id",
		time.Now(), pq.Array(ids), archivierbareStatus))
	if err != nil {
		return nil, fmt.Errorf("ArchiveTasks failed: %w", err)
	}
	return archiviert, nil
}

// AutoArchiveOldTasks legt Entschiedenes ins Archiv, dessen Termin mehr als daysAfterEvent Tage
// zurückliegt.
func (s *Store) AutoArchiveOldTasks(ctx context.Context, daysAfterEvent int) (int, error) {
	cutoffDate := time.Now().AddDate(0, 0, -daysAfterEvent)
	result, err := s.db.ExecContext(ctx, `
		UPDATE tasks SET archived_at = $1
		WHERE archived_at IS NULL AND status = ANY($2) AND due_date IS NOT NULL AND due_date < $3`,
		time.Now(), archivierbareStatus, cutoffDate)
	if err != nil {
		return 0, err
	}
	count, _ := result.RowsAffected()
	return int(count), nil
}
