// config.go – Hauptkonfiguration der Anwendung.
//
// Lädt die Konfiguration aus Umgebungsvariablen und .env-Dateien.
package config

import (
	"os"
	"time"
)

// LoadConfig liest die Konfiguration aus Umgebungsvariablen
func LoadConfig() (*Config, error) {
	cfg := &Config{
		Security: SecurityConfig{
			TrustProxy:          os.Getenv("TRUST_PROXY") == "true",
			DisableAuth:         os.Getenv("DISABLE_AUTH") == "true", // in der Produktion startet der Server so nicht (Validate)
			Env:                 os.Getenv("ENV"),
			SessionTTL:          getDurationEnv("SESSION_TTL", 24*time.Hour),
			ApprovalTokenTTL:    getDurationEnv("APPROVAL_TOKEN_TTL", 14*24*time.Hour), // Link jeder Stelle, wie bisher der Zweigleitung
			LoginRateLimit:      RateLimitConfig{MaxRequests: getIntEnv("LOGIN_RATE_LIMIT", 15), Window: time.Minute},
			TaskCreateRateLimit: RateLimitConfig{MaxRequests: getIntEnv("TASK_CREATE_RATE_LIMIT", 200), Window: time.Hour},
			GeneralAPIRateLimit: RateLimitConfig{MaxRequests: getIntEnv("API_RATE_LIMIT", 1000), Window: time.Minute},
		},
		Server: ServerConfig{
			Port:      getEnv("PORT", "8080"),
			AppURL:    getEnv("APP_URL", "http://localhost:8080"),
			StaticDir: getEnv("STATIC_DIR", "./frontend/dist"),
		},
		DB: DatabaseConfig{
			User:     envOrDefault("POSTGRES_USER", os.Getenv("DB_USER")),
			Password: envOrDefault("POSTGRES_PASSWORD", os.Getenv("DB_PASSWORD")),
			Host:     envOrDefault("POSTGRES_HOST", envOrDefault("DB_HOST", "localhost")),
			Port:     envOrDefault("POSTGRES_PORT", envOrDefault("DB_PORT", "5432")),
			Name:     envOrDefault("POSTGRES_DB", os.Getenv("DB_NAME")),
			SSLMode:  envOrDefault("DB_SSL_MODE", "disable"),
		},
		Email: EmailConfig{
			SMTPHost:       os.Getenv("SMTP_HOST"),
			SMTPPort:       os.Getenv("SMTP_PORT"),
			SMTPUser:       os.Getenv("SMTP_USER"),
			SMTPPass:       envOrDefaultNonEmpty("SMTP_PASSWORD", os.Getenv("SMTP_PASS")),
			SMTPFrom:       os.Getenv("SMTP_FROM"),
			SMTPSkipVerify: os.Getenv("SMTP_SKIP_VERIFY") == "true",

			IMAPHost:    os.Getenv("IMAP_HOST"),
			IMAPPort:    os.Getenv("IMAP_PORT"),
			MailDomain:  os.Getenv("MAIL_DOMAIN"),
			AdminEmails: parseAdminEmails(os.Getenv("ADMIN_EMAILS")),

			ReplyTo: os.Getenv("MAIL_REPLY_TO"),
		},
		Features: FeaturesConfig{
			ArchiveAgeDays:        getIntEnv("ARCHIVE_AGE_DAYS", 7),
			DeleteArchivedDays:    getIntEnv("DELETE_ARCHIVED_DAYS", 365),
			CalendarExportEnabled: os.Getenv("CALENDAR_EXPORT_ENABLED") == "true",
			CalendarExportDay:     getEnv("CALENDAR_EXPORT_DAY", "Monday"),
			CalendarExportTime:    getEnv("CALENDAR_EXPORT_TIME", "07:00"),
		},
		Paths: PathConfig{
			UploadDir: getEnv("UPLOAD_DIR", "./uploads"),
			LogFile:   os.Getenv("LOG_FILE"),
		},
	}

	return cfg, nil
}
