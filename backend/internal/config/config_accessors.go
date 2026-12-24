// config_accessors.go – Getter-Methoden für die Konfiguration.
//
// Bietet typsichere Zugriffsmethoden auf Konfigurationswerte.
package config

import (
	"net/url"

	"schul-orga/backend/internal/util"
)

// GetDSN liefert den Datenbank-Connection-String; die Datenbank rechnet in der Zeitzone der Schule.
// Hinweis: Nutzername und Passwort werden URL-kodiert, um Sonderzeichen zu erlauben (z. B. § oder @)
func (c *Config) GetDSN() string {
	return "postgres://" +
		url.QueryEscape(c.DB.User) + ":" +
		url.QueryEscape(c.DB.Password) + "@" +
		c.DB.Host + ":" +
		c.DB.Port + "/" +
		c.DB.Name + "?sslmode=" +
		c.DB.SSLMode +
		"&timezone=" + url.QueryEscape(util.Zeitzone)
}
