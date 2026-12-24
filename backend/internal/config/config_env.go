// config_env.go – Umgebungsvariablen-Parsing.
//
// Liest und konvertiert Umgebungsvariablen in Konfigurationsstrukturen.
package config

import (
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"
)

// envOrDefault gibt den Wert der Umgebungsvariable zurück oder den Default, falls nicht gesetzt
func envOrDefault(key, defaultValue string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultValue
}

// envOrDefaultNonEmpty gibt den Wert der Umgebungsvariable zurück, wenn gesetzt und nicht leer.
// Andernfalls wird der Default-Wert zurückgegeben.
func envOrDefaultNonEmpty(key, defaultValue string) string {
	if v, ok := os.LookupEnv(key); ok && strings.TrimSpace(v) != "" {
		return v
	}
	return defaultValue
}

// Hilfsfunktion: Umgebungsvariable mit Default lesen
func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists && strings.TrimSpace(value) != "" {
		return value
	}
	return fallback
}

func getIntEnv(key string, fallback int) int {
	str := os.Getenv(key)
	if str == "" {
		return fallback
	}
	val, err := strconv.Atoi(str)
	if err != nil {
		slog.Warn("Invalid integer env var, using default", "key", key, "value", str, "default", fallback)
		return fallback
	}
	return val
}

func getDurationEnv(key string, fallback time.Duration) time.Duration {
	str := os.Getenv(key)
	if str == "" {
		return fallback
	}
	val, err := time.ParseDuration(str)
	if err != nil {
		slog.Warn("Invalid duration env var, using default", "key", key, "value", str, "default", fallback)
		return fallback
	}
	return val
}

func parseAdminEmails(raw string) []string {
	parts := strings.Split(raw, ",")
	adminEmails := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed == "" {
			continue
		}
		adminEmails = append(adminEmails, trimmed)
	}
	return adminEmails
}
