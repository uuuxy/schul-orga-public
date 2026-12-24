// meldungen.go – Die offenen Meldungen: Ereignisse im Verlauf, zu denen Mails und
// Live-Aktualisierung noch ausstehen (Migration 054, ein Trigger legt sie an). Dazu die Links,
// die erst mit ihrer Mail entstehen: Status-Link der Lehrkraft und Anfrage-Link einer Stelle.
package store

import (
	"context"
	"fmt"

	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/util"
)

// OffeneMeldungen gibt die Ereignisse, deren Meldungen ausstehen, älteste zuerst, höchstens limit.
func (s *Store) OffeneMeldungen(ctx context.Context, limit int) ([]domain.Protokolleintrag, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT e.id, e.task_id, e.art, e.stelle, e.text, e.wer, e.zeit
		FROM offene_meldungen o JOIN task_ereignisse e ON e.id = o.ereignis_id
		ORDER BY e.id
		LIMIT $1`, limit)
	if err != nil {
		return nil, fmt.Errorf("OffeneMeldungen failed: %w", err)
	}
	defer rows.Close()
	var offen []domain.Protokolleintrag
	for rows.Next() {
		var p domain.Protokolleintrag
		if err := rows.Scan(&p.Nr, &p.TaskID, &p.Art, &p.Stelle, &p.Text, &p.Wer, &p.Zeit); err != nil {
			return nil, fmt.Errorf("OffeneMeldungen failed: %w", err)
		}
		offen = append(offen, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("OffeneMeldungen failed: %w", err)
	}
	return offen, nil
}

// Gemeldet schließt die Meldung zum Ereignis nr.
func (s *Store) Gemeldet(ctx context.Context, nr int64) error {
	if _, err := s.db.ExecContext(ctx, "DELETE FROM offene_meldungen WHERE ereignis_id = $1", nr); err != nil {
		return fmt.Errorf("Gemeldet failed: %w", err)
	}
	return nil
}

// AnfrageLinkSetzen speichert den Link einer Beteiligung, der mit ihrer Anfrage-Mail entsteht,
// nur als Hash. Ein früherer Link der Beteiligung gilt danach nicht mehr.
func (s *Store) AnfrageLinkSetzen(ctx context.Context, beteiligungID int, token string) error {
	if _, err := s.db.ExecContext(ctx, "UPDATE task_approvals SET token_hash = $1 WHERE id = $2",
		util.HashToken(token), beteiligungID); err != nil {
		return fmt.Errorf("AnfrageLinkSetzen failed: %w", err)
	}
	return nil
}

// StatusLinkSetzen speichert den Status-Link der Lehrkraft, der mit ihrer Bestätigung entsteht,
// nur als Hash.
func (s *Store) StatusLinkSetzen(ctx context.Context, taskID int, token string) error {
	if _, err := s.db.ExecContext(ctx, "UPDATE tasks SET tracking_token_hash = $1 WHERE id = $2",
		util.HashToken(token), taskID); err != nil {
		return fmt.Errorf("StatusLinkSetzen failed: %w", err)
	}
	return nil
}
