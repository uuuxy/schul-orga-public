// handler_core.go – Kern-Handler-Struktur und Initialisierung.
//
// Definiert den zentralen API-Handler mit Store, Notifier und Konfiguration.
package api

import (
	"net/http"

	"schul-orga/backend/internal/api/approvals"
	"schul-orga/backend/internal/api/auth"
	"schul-orga/backend/internal/api/kollegium"
	"schul-orga/backend/internal/api/live"
	"schul-orga/backend/internal/api/tasks"
	"schul-orga/backend/internal/api/uploads"
	"schul-orga/backend/internal/config"
	"schul-orga/backend/internal/mail"
	"schul-orga/backend/internal/store"
)

// Handler verknüpft HTTP-Endpunkte mit Repositories und übergreifenden Diensten.
type Handler struct {
	store     store.Repository
	notifier  mail.Notifier
	live      *live.Hub
	config    *config.Config
	Auth      *auth.Handler
	Tasks     *tasks.Handler
	Approvals *approvals.Handler
	Kollegium *kollegium.Handler
	Uploads   *uploads.Handler
}

func NewHandler(repo store.Repository, notifier mail.Notifier, cfg *config.Config) *Handler {
	hub := live.NeuerHub()
	h := &Handler{
		store:     repo,
		notifier:  notifier,
		live:      hub,
		config:    cfg,
		Auth:      auth.NewHandler(repo, cfg),
		Tasks:     tasks.NewHandler(repo, notifier, cfg, hub),
		Kollegium: kollegium.NewHandler(repo),
		Uploads:   uploads.NewHandler(repo, cfg),
	}
	h.Approvals = approvals.NewHandler(repo, h.Tasks, h.Uploads)
	return h
}

// LiveStrom ist die Live-Verbindung der angemeldeten Person (GET /api/events).
func (h *Handler) LiveStrom() http.HandlerFunc { return h.live.Strom(auth.Person) }

// Shutdown schließt die Live-Verbindungen; offen hielten sie den Server beim Beenden auf.
func (h *Handler) Shutdown() { h.live.Beenden() }
