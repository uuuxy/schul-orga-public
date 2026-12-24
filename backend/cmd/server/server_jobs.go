// server_jobs.go – Hintergrund-Jobs: Aufräumen, Mailversand, Kalender-Export.
package main

import (
	"context"
	"log/slog"
	"time"

	"schul-orga/backend/internal/config"
	"schul-orga/backend/internal/kalender"
	"schul-orga/backend/internal/mail"
	"schul-orga/backend/internal/store"
	"schul-orga/backend/internal/util"
	"schul-orga/backend/internal/worker"
)

func startWorkers(appCtx context.Context, s *store.Store, cfg *config.Config) *mail.Warteschlange {
	util.ImHintergrund(appCtx, "Aufräumen", func(ctx context.Context) { startAutoCleanup(ctx, s, cfg) })
	util.ImHintergrund(appCtx, "Sitzungen", func(ctx context.Context) { startSessionCleanup(ctx, s) })

	// Mails gehen in die Warteschlange, der Worker schickt sie hinaus.
	mailer := mail.NewMailer(cfg.Email, cfg.Server.AppURL)
	util.ImHintergrund(appCtx, "Mails", worker.NewMailWorker(s, mailer).Start)

	// Wöchentlicher Kalender-Export an die Stelle „Kalender-Verwaltung“ (ohne Angabe aus)
	util.ImHintergrund(appCtx, "Kalender-Export", kalender.NeuerExport(s, mailer, cfg.Features).Starten)

	return mail.NeueWarteschlange(s, cfg.Server.AppURL)
}

func startAutoCleanup(ctx context.Context, s *store.Store, cfg *config.Config) {
	slog.Info("[STARTUP] Starte automatische Bereinigung (alle 24h)")

	// Bereinigung direkt beim Start ausführen
	runCleanupTasks(s, ctx, cfg)

	// Danach alle 24 Stunden
	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			slog.Info("Auto-Bereinigung wird beendet...")
			return
		case <-ticker.C:
			runCleanupTasks(s, ctx, cfg)
		}
	}
}

// runCleanupTasks führt alle Bereinigungen aus
func runCleanupTasks(s *store.Store, ctx context.Context, cfg *config.Config) {
	// 1) Aufgaben automatisch archivieren (älter als konfiguriert)
	archiveDays := cfg.Features.ArchiveAgeDays
	archiveCount, err := s.AutoArchiveOldTasks(ctx, archiveDays)
	if err != nil {
		slog.Error("Auto-Archivierung fehlgeschlagen", "error", err)
	} else if archiveCount > 0 {
		slog.Info("Automatisch archivierte Aufgaben", "count", archiveCount, "age_days", archiveDays)
	}

	// 2) Archivierte Aufgaben nach konfigurierter Zeit löschen
	deleteDays := cfg.Features.DeleteArchivedDays
	deleteCount, err := s.AltesArchivLoeschen(ctx, deleteDays, cfg.Paths.UploadDir)
	if err != nil {
		slog.Error("Löschen alter Archivaufgaben fehlgeschlagen", "error", err)
	} else if deleteCount > 0 {
		slog.Info("Aufgaben endgültig gelöscht", "count", deleteCount, "archived_days", deleteDays)
	}

	// 3) Verwaiste Anhänge bereinigen (älter als 24 Stunden)
	orphanedCount, err := s.VerwaisteAnhaengeLoeschen(ctx, 24*time.Hour, cfg.Paths.UploadDir)
	if err != nil {
		slog.Error("Bereinigung verwaister Anhänge fehlgeschlagen", "error", err)
	} else if orphanedCount > 0 {
		slog.Info("Verwaiste Anhänge bereinigt", "count", orphanedCount)
	}

	// 4) Wer das Kollegium vor mehr als zwölf Monaten verlassen hat, wird endgültig gelöscht
	if n, err := s.LoescheEntfernte(ctx, 12); err != nil {
		slog.Error("Entfernte Lehrkräfte nicht gelöscht", "error", err)
	} else if n > 0 {
		slog.Info("Entfernte Lehrkräfte endgültig gelöscht", "count", n)
	}

	// 5) Wünsche, Angaben und Zuteilungen gibt es für das vorige, das laufende und das nächste
	// Schuljahr; was davor liegt, kann niemand mehr ansehen.
	if n, err := s.LoescheAltePlanung(ctx, util.Vorjahr(util.CurrentSchoolYear())); err != nil {
		slog.Error("Alte Planung nicht gelöscht", "error", err)
	} else if n > 0 {
		slog.Info("Planung früherer Schuljahre gelöscht", "count", n)
	}
}

func startSessionCleanup(ctx context.Context, s *store.Store) {
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			slog.Info("Session-Bereinigung wird beendet...")
			return
		case <-ticker.C:
			if err := s.CleanupSessions(ctx); err != nil {
				slog.Error("Session-Bereinigung fehlgeschlagen", "error", err)
			}
		}
	}
}
