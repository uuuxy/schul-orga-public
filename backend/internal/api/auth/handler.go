// handler.go – Authentifizierungs-Handler (Login, Logout, Session).
//
// Verwaltet die IMAP-basierte Anmeldung und Session-Verwaltung.
package auth

import (
	"context"

	"schul-orga/backend/internal/config"
	"schul-orga/backend/internal/schulkonto"
	"schul-orga/backend/internal/store"
)

type Handler struct {
	store  store.Repository
	config *config.Config
	// pruefen fragt den Mailserver der Schule nach Name und Passwort und liefert die Adresse.
	pruefen  func(ctx context.Context, name, passwort string) (string, error)
	schlange schlange
}

func NewHandler(s store.Repository, c *config.Config) *Handler {
	server := schulkonto.Mailserver{Host: c.Email.IMAPHost, Port: c.Email.IMAPPort, Domain: c.Email.MailDomain}
	return &Handler{
		store:   s,
		config:  c,
		pruefen: server.PruefeSchulkonto,
	}
}
