// config_accessors.go – Getter-Methoden für die Konfiguration.
//
// Bietet typsichere Zugriffsmethoden auf Konfigurationswerte.
package config

import (
	"net"
	"net/url"

	"schul-orga/backend/internal/util"
)

// GetDSN liefert die Adresse der Datenbank; sie rechnet in der Zeitzone der Schule.
func (c *Config) GetDSN() string {
	adresse := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(c.DB.User, c.DB.Password),
		Host:     net.JoinHostPort(c.DB.Host, c.DB.Port),
		Path:     "/" + c.DB.Name,
		RawQuery: url.Values{"sslmode": {c.DB.SSLMode}, "timezone": {util.Zeitzone}}.Encode(),
	}
	return adresse.String()
}
