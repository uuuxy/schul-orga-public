// main.go – Einstiegspunkt der Server-Anwendung.
//
// Initialisiert Konfiguration, Datenbank, Mailer, Worker und HTTP-Server.
package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"schul-orga/backend/internal/api"
	"schul-orga/backend/internal/config"
	"schul-orga/backend/internal/store"
	"schul-orga/backend/internal/util"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/joho/godotenv"
)

func loadConfigAndLogger() *config.Config {
	// 0. .env Datei laden, falls vorhanden
	if err := godotenv.Load(); err != nil {
		// Standard-Logger vor Initialisierung nutzen
		if !util.IsProduction(os.Getenv("ENV")) {
			slog.Info("Keine .env Datei gefunden, nutze System-Umgebungsvariablen")
		}
	}

	// 0.1 Konfiguration laden und validieren
	cfg, err := config.LoadConfig()
	if err != nil {
		slog.Error("Konfiguration konnte nicht geladen werden", "error", err)
		os.Exit(1)
	}
	if err := cfg.Validate(); err != nil {
		slog.Error("Konfiguration ungültig", "error", err)
		os.Exit(1)
	}

	// 0.2 Strukturiertes Logging initialisieren
	util.InitLogger(cfg.Security.Env, cfg.Paths.LogFile)
	slog.Info("Starting Schul-Orga", "env", cfg.Security.Env, "port", cfg.Server.Port)
	if err := beschreibbar(cfg.Paths.UploadDir); err != nil {
		slog.Error("In UPLOAD_DIR lässt sich nichts ablegen", "ordner", cfg.Paths.UploadDir, "error", err)
		os.Exit(1)
	}

	return cfg
}

func initStore(cfg *config.Config) *store.Store {
	// 1. Init Store
	if cfg == nil {
		slog.Error("CRITICAL: cfg is nil right before store.NewStore!")
		os.Exit(1)
	}
	slog.Info("DB Connection Attempt", "host", cfg.DB.Host, "user", cfg.DB.User, "db_name", cfg.DB.Name)
	s, err := store.NewStore("postgres", cfg.GetDSN())
	if err != nil {
		slog.Error("Failed to init store", "error", err)
		os.Exit(1)
	}

	// Admins aus ADMIN_EMAILS in die Rollen übernehmen. Die Stellen (Hausmeister, Technik …)
	// sind keine Benutzerrollen; ihre Adressen stehen unter Einstellungen → Abteilungen.
	if err := s.SyncAdmins(context.Background(), cfg.Email.AdminEmails); err != nil {
		slog.Error("Fehler beim Synchronisieren der Rollen", "error", err)
		// Nicht fatal, aber Fehler loggen
	} else {
		slog.Info("Admins aus der Konfiguration übernommen", "admins", len(cfg.Email.AdminEmails))
	}

	if err := s.SeedStundentafel(context.Background()); err != nil {
		slog.Error("Die Stundentafel konnte nicht eingetragen werden", "error", err)
	}

	return s
}

func setupRouter(h *api.Handler, cfg *config.Config) *chi.Mux {
	// 4. Router
	r := chi.NewRouter()
	// Text geht gepackt hinaus. Ganz außen, damit die Live-Verbindung ihre Meldungen sofort loswird.
	r.Use(middleware.Compress(5))
	r.Use(util.SlogRequestLogger(cfg.Security.TrustProxy))
	r.Use(middleware.Recoverer)
	r.Use(h.Auth.SecurityHeaders)

	registerAPIRoutes(r, h)
	setupFrontend(r, cfg.Server.StaticDir)

	return r
}

func startServer(r *chi.Mux, cfg *config.Config) (*http.Server, chan os.Signal) {
	server := &http.Server{
		Addr:              ":" + cfg.Server.Port,
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       20 * time.Second,
		IdleTimeout:       120 * time.Second,
		// DESIGN: WriteTimeout wird bewusst NICHT gesetzt.
		// SSE-Verbindungen (Server-Sent Events) müssen dauerhaft offen bleiben.
		// Ein WriteTimeout würde alle SSE-Streams nach Ablauf der Zeit abbrechen.
		// Caddy (Reverse Proxy) übernimmt den Schutz vor Slow-Loris auf der externen Seite.
	}

	// Geordnetes Herunterfahren (Graceful Shutdown)
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		slog.Info("Server starting", "port", cfg.Server.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("Server failed to start", "error", err)
			os.Exit(1)
		}
	}()

	return server, stop
}

// @host localhost:8080
// @BasePath /api
func main() {
	util.SchulzeitEinstellen()
	cfg := loadConfigAndLogger()
	s := initStore(cfg)

	// Globalen Kontext für das geordnete Herunterfahren von Workern erstellen
	appCtx, cancelApp := context.WithCancel(context.Background())
	queuedNotifier := startWorkers(appCtx, s, cfg)
	// 4. Handler und Melder (Mails folgen dem Verlauf der Anträge)
	h := api.NewHandler(s, queuedNotifier, cfg)
	h.Tasks.MelderStarten(appCtx)
	r := setupRouter(h, cfg)

	server, stop := startServer(r, cfg)

	<-stop
	slog.Info("Shutdown-Signal empfangen, schließe Verbindungen...")

	// Alle Hintergrund-Worker zum Stoppen signalisieren
	cancelApp()

	// Logik-Fix: SSE-Hub stoppen, um Goroutinen und Client-Verbindungen freizugeben
	h.Shutdown()

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		// Fehler loggen und mit Fehlerstatus beenden
		// Dies stellt sicher, dass ein unsauberes Herunterfahren nicht lautlos passiert
		slog.Error("Graceful Shutdown fehlgeschlagen (erzwungenes Beenden)", "error", err)
		os.Exit(1)
	}
	slog.Info("Server sauber gestoppt")
}
