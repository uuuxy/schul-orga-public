// ereignisse.go – Der Verlauf eines Antrags, als Protokoll, das nur wächst.
//
// Jede Änderung an einem Antrag schreibt ihr Ereignis mit protokollieren, in derselben
// Transaktion wie die Änderung selbst: Was im Verlauf steht, ist geschehen, und was geschehen
// ist, steht im Verlauf. Ändern lässt sich ein Eintrag nicht (Trigger, Migration 052).
package store

import (
	"context"
	"fmt"

	"github.com/lib/pq"

	"schul-orga/backend/internal/domain"
)

// protokollieren schreibt dasselbe Ereignis für jeden der Anträge.
func protokollieren(ctx context.Context, db sqlAusfuehrer, e domain.Ereignis, taskIDs ...int) error {
	if len(taskIDs) == 0 {
		return nil
	}
	_, err := db.ExecContext(ctx, `
		INSERT INTO task_ereignisse (task_id, art, stelle, text, wer)
		SELECT unnest($1::int[]), $2, $3, $4, $5`,
		pq.Array(taskIDs), e.Art, e.Stelle, e.Text, e.Wer)
	if err != nil {
		return fmt.Errorf("protokollieren (%s) failed: %w", e.Art, err)
	}
	return nil
}

// anfrageEreignis: Eine Stelle, die zustimmen muss, wird angefragt, die anderen informiert.
func anfrageEreignis(a domain.TaskApproval, wer string) domain.Ereignis {
	art := domain.EreignisAngefragt
	if a.Status == domain.StatusNotified {
		art = domain.EreignisInformiert
	}
	return domain.Ereignis{Art: art, Stelle: a.Role, Wer: wer}
}

// verlaufFuer lädt den Verlauf mehrerer Anträge in einer Abfrage, in der Reihenfolge der
// Aufzeichnung.
func (s *Store) verlaufFuer(ctx context.Context, taskIDs []int) (map[int][]domain.Ereignis, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT task_id, art, stelle, text, wer, zeit
		FROM task_ereignisse
		WHERE task_id = ANY($1)
		ORDER BY task_id, id`, pq.Array(taskIDs))
	if err != nil {
		return nil, fmt.Errorf("verlaufFuer failed: %w", err)
	}
	defer rows.Close()

	verlauf := make(map[int][]domain.Ereignis)
	for rows.Next() {
		var taskID int
		var e domain.Ereignis
		if err := rows.Scan(&taskID, &e.Art, &e.Stelle, &e.Text, &e.Wer, &e.Zeit); err != nil {
			return nil, fmt.Errorf("verlaufFuer failed: %w", err)
		}
		verlauf[taskID] = append(verlauf[taskID], e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("verlaufFuer failed: %w", err)
	}
	return verlauf, nil
}

// KommentarSchreiben hängt einen Kommentar an den Verlauf. Lehrkraft und Stellen lesen ihn mit,
// anders als die internen Notizen. Kommentieren geht in jedem Stand des Antrags.
func (s *Store) KommentarSchreiben(ctx context.Context, taskID int, stelle, text, wer string) error {
	return protokollieren(ctx, s.db, domain.Ereignis{Art: domain.EreignisKommentar, Stelle: stelle, Text: text, Wer: wer}, taskID)
}
