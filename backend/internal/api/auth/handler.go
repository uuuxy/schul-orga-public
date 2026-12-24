// handler.go – Authentifizierungs-Handler (Login, Logout, Session).
//
// Verwaltet die IMAP-basierte Anmeldung und Session-Verwaltung.
package auth

import (
	"schul-orga/backend/internal/config"
	"schul-orga/backend/internal/store"
)

type Handler struct {
	store  store.Repository
	config *config.Config
}

func NewHandler(s store.Repository, c *config.Config) *Handler {
	return &Handler{
		store:  s,
		config: c,
	}
}
