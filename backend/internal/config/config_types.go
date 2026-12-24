// config_types.go – Konfigurationstypen.
//
// Definiert alle Strukturen für Server-, DB-, E-Mail- und Sicherheitskonfiguration.
package config

import (
	"cmp"
	"strings"
	"time"
)

// SecurityConfig enthält Sicherheits- und Authentifizierungs-Einstellungen
type SecurityConfig struct {
	TrustProxy          bool
	DisableAuth         bool
	Env                 string
	SessionTTL          time.Duration
	ApprovalTokenTTL    time.Duration
	LoginRateLimit      RateLimitConfig
	TaskCreateRateLimit RateLimitConfig
	GeneralAPIRateLimit RateLimitConfig
}

// ServerConfig enthält HTTP-Server-Einstellungen
type ServerConfig struct {
	Port      string
	AppURL    string
	StaticDir string
}

// Seite ist die volle Adresse einer Seite, etwa für den Knopf in einer Mail.
func (s ServerConfig) Seite(pfad string) string {
	return strings.TrimRight(cmp.Or(s.AppURL, "http://localhost:8080"), "/") + pfad
}

// DatabaseConfig enthält Datenbank-Einstellungen
type DatabaseConfig struct {
	User     string
	Password string
	Host     string
	Port     string
	Name     string
	SSLMode  string
}

// EmailConfig enthält SMTP- und IMAP-Einstellungen
type EmailConfig struct {
	// SMTP
	SMTPHost       string
	SMTPPort       string
	SMTPUser       string
	SMTPPass       string
	SMTPFrom       string
	SMTPSkipVerify bool

	// IMAP
	IMAPHost    string
	IMAPPort    string
	MailDomain  string
	AdminEmails []string

	// ReplyTo: Antwortadresse aller Mails (MAIL_REPLY_TO). Die Adressen der Stellen und Zweige
	// stehen in der Datenbank (Einstellungen → Abteilungen), nicht in der Umgebung.
	ReplyTo string
}

// FeaturesConfig enthält Feature-Flags und Einstellungen
type FeaturesConfig struct {
	ArchiveAgeDays        int
	DeleteArchivedDays    int
	CalendarExportEnabled bool
	CalendarExportDay     string
	CalendarExportTime    string
}

// PathConfig enthält Pfade im Dateisystem
type PathConfig struct {
	UploadDir string
	LogFile   string
}

// Config enthält die gesamte Anwendungskonfiguration
type Config struct {
	Security SecurityConfig
	Server   ServerConfig
	DB       DatabaseConfig
	Email    EmailConfig
	Features FeaturesConfig
	Paths    PathConfig
}

// RateLimitConfig definiert Parameter für Rate-Limiting
type RateLimitConfig struct {
	MaxRequests int
	Window      time.Duration
}
