package store

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"schul-orga/backend/internal/domain"
)

// Nach einem Jahr im Archiv ist ein Antrag samt Datei weg, vorher nicht, auch wenn weniger Tage
// eingestellt sind. Ein Anhang ohne Antrag bleibt einen Tag, so lange kann ein Formular offen sein.
func TestAufraeumen(t *testing.T) {
	s, ctx, dir := NewTestStore(t), context.Background(), t.TempDir()
	lege := func(name, alterDerDatei string) int {
		t.Helper()
		pruefe(t, os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o600))
		id, err := s.CreateAttachment(ctx, domain.Attachment{Filename: name, Path: name, FileType: "application/pdf", Von: "lk@schule.test"})
		pruefe(t, err)
		_, err = s.db.ExecContext(ctx, "UPDATE attachments SET created_at = NOW() - $2::interval WHERE id = $1", id, alterDerDatei)
		pruefe(t, err)
		return id
	}
	antrag := func(name string, tageImArchiv int) int {
		t.Helper()
		id, err := s.CreateTaskWithAttachments(ctx, domain.Task{Title: name, Status: domain.StatusApproved, RequestorEmail: "lk@schule.test", Category: "Test"},
			[]int{lege(name, "500 days")}, nil)
		pruefe(t, err)
		_, err = s.db.ExecContext(ctx, "UPDATE tasks SET archived_at = NOW() - make_interval(days => $2) WHERE id = $1", id, tageImArchiv)
		pruefe(t, err)
		return id
	}
	alt, jung := antrag("alt.pdf", 400), antrag("jung.pdf", 100)
	lege("vergessen.pdf", "2 days")
	lege("gerade.pdf", "1 hour")
	for adresse, erwartet := range map[string]int{"lk@schule.test": 2, "andere@schule.test": 0} {
		if n, err := s.WartendeAnhaenge(ctx, adresse); err != nil || n != erwartet {
			t.Errorf("ohne Antrag von %s: %d, %v", adresse, n, err)
		}
	}

	if n, err := s.AltesArchivLoeschen(ctx, 10, dir); err != nil || n != 1 {
		t.Errorf("Archiv: %d gelöscht, %v", n, err)
	}
	if n, err := s.VerwaisteAnhaengeLoeschen(ctx, 24*time.Hour, dir); err != nil || n != 1 {
		t.Errorf("Anhänge: %d gelöscht, %v", n, err)
	}
	if _, err := s.GetTaskByID(ctx, alt); err == nil {
		t.Error("der alte Antrag ist noch da")
	}
	if a, err := s.GetTaskByID(ctx, jung); err != nil || len(a.Attachments) != 1 {
		t.Errorf("der junge Antrag: %+v, %v", a, err)
	}
	for name, da := range map[string]bool{"alt.pdf": false, "vergessen.pdf": false, "jung.pdf": true, "gerade.pdf": true} {
		if _, err := os.Stat(filepath.Join(dir, name)); (err == nil) != da {
			t.Errorf("%s: %v, erwartet da: %t", name, err, da)
		}
	}
}
