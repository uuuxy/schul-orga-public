// config_validate.go – Konfigurationsvalidierung.
//
// Prüft beim Start, ob alle Pflicht-Konfigurationswerte gesetzt sind.
package config

import (
	"fmt"
	"log/slog"
	"strings"

	"schul-orga/backend/internal/util"
)

// Validate prüft kritische Konfiguration
func (c *Config) Validate() error {
	if c.DB.User == "" || c.DB.Password == "" || c.DB.Name == "" {
		return fmt.Errorf("database configuration missing")
	}
	if c.Email.SMTPHost == "" || c.Email.SMTPPort == "" || c.Email.SMTPUser == "" || c.Email.SMTPPass == "" || c.Email.SMTPFrom == "" {
		return fmt.Errorf("SMTP configuration missing")
	}

	if util.IsProduction(c.Security.Env) && c.Security.DisableAuth {
		return fmt.Errorf("CRITICAL SECURITY RISK: DISABLE_AUTH is set to true in production environment. Refusing to start.")
	}

	if util.IsProduction(c.Security.Env) && c.Email.SMTPSkipVerify {
		return fmt.Errorf("CRITICAL SECURITY RISK: SMTP_SKIP_VERIFY is set to true in production environment. Magic-Link mails would be exposed to MITM. Refusing to start.")
	}

	if err := c.validateAnmeldung(); err != nil {
		return err
	}

	// Im Docker-Netz („db“) und auf demselben Rechner führt die Leitung zur Datenbank nicht nach draußen.
	fremderRechner := strings.Contains(c.DB.Host, ".") && !strings.HasPrefix(c.DB.Host, "127.")
	if util.IsProduction(c.Security.Env) && fremderRechner && c.DB.SSLMode == "disable" {
		slog.Warn("Die Verbindung zur Datenbank geht unverschlüsselt über das Netz, bitte DB_SSL_MODE setzen", "host", c.DB.Host)
	}

	return nil
}

// validateAnmeldung: Ohne den Mailserver der Schule kann sich niemand anmelden, ohne ADMIN_EMAILS auch
// nicht. Hinein darf nur, wer eingetragen ist: Diese Adressen kommen als Erste und tragen die anderen ein.
func (c *Config) validateAnmeldung() error {
	if c.Security.DisableAuth {
		return nil
	}
	if c.Email.IMAPHost == "" || c.Email.IMAPPort == "" || c.Email.MailDomain == "" {
		return fmt.Errorf("IMAP configuration missing (IMAP_HOST, IMAP_PORT, MAIL_DOMAIN required when auth is enabled)")
	}
	if len(c.Email.AdminEmails) == 0 {
		return fmt.Errorf("ADMIN_EMAILS missing (required when auth is enabled: only registered people can sign in)")
	}
	return nil
}
