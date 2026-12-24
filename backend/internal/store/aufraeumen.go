// aufraeumen.go – Was einmal am Tag endgültig verschwindet: alte Anträge aus dem Archiv und
// Anhänge, die nie zu einem Antrag kamen, je mit ihren Dateien.
package store

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/lib/pq"
)

// mindestensImArchiv: Früher als nach einem Jahr löscht nichts, auch wenn DELETE_ARCHIVED_DAYS es will.
const mindestensImArchiv = 365

// AltesArchivLoeschen löscht Anträge, die länger als tage im Archiv liegen, mit Verlauf,
// Beteiligungen und Anhängen. Eine Kopie bleibt nur in den Sicherungen, bis auch die ablaufen.
func (s *Store) AltesArchivLoeschen(ctx context.Context, tage int, uploadDir string) (int, error) {
	var anzahl int
	var dateien []string
	err := s.db.QueryRowContext(ctx, `
		WITH alt AS (SELECT id FROM tasks WHERE archived_at < NOW() - make_interval(days => $1)),
		     geloescht AS (DELETE FROM tasks WHERE id IN (SELECT id FROM alt) RETURNING id)
		SELECT (SELECT COUNT(*) FROM geloescht), ARRAY(SELECT path FROM attachments WHERE task_id IN (SELECT id FROM alt))`,
		max(tage, mindestensImArchiv)).Scan(&anzahl, pq.Array(&dateien))
	if err != nil {
		return 0, fmt.Errorf("AltesArchivLoeschen: %w", err)
	}
	dateienLoeschen(uploadDir, dateien)
	return anzahl, nil
}

// VerwaisteAnhaengeLoeschen löscht, was vor mehr als alter hochgeladen wurde und zu keinem Antrag
// gehört: Das Formular wurde nicht abgeschickt oder der Anhang wieder entfernt.
func (s *Store) VerwaisteAnhaengeLoeschen(ctx context.Context, alter time.Duration, uploadDir string) (int, error) {
	rows, err := s.db.QueryContext(ctx,
		"DELETE FROM attachments WHERE task_id IS NULL AND created_at < $1 RETURNING path", time.Now().Add(-alter))
	if err != nil {
		return 0, fmt.Errorf("VerwaisteAnhaengeLoeschen: %w", err)
	}
	defer rows.Close()
	var dateien []string
	for rows.Next() {
		var datei string
		if err := rows.Scan(&datei); err != nil {
			return 0, fmt.Errorf("VerwaisteAnhaengeLoeschen: %w", err)
		}
		dateien = append(dateien, datei)
	}
	if err := rows.Err(); err != nil {
		return 0, fmt.Errorf("VerwaisteAnhaengeLoeschen: %w", err)
	}
	dateienLoeschen(uploadDir, dateien)
	return len(dateien), nil
}

func dateienLoeschen(uploadDir string, dateien []string) {
	for _, datei := range dateien {
		if err := os.Remove(filepath.Join(uploadDir, datei)); err != nil && !os.IsNotExist(err) {
			slog.Warn("Eine Datei ließ sich nicht löschen", "datei", datei, "error", err)
		}
	}
}
