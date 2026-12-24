// request_logger.go – Eine Zeile im Protokoll je Anfrage.
package util

import (
	"log/slog"
	"net/http"
	"strings"
	"time"
)

// statusRecorder merkt sich den Statuscode der Antwort.
type statusRecorder struct {
	http.ResponseWriter
	statusCode int
}

func (sr *statusRecorder) WriteHeader(code int) {
	sr.statusCode = code
	sr.ResponseWriter.WriteHeader(code)
}

// Unwrap: So erreicht http.ResponseController die Verbindung selbst, etwa um Ereignisse der
// Live-Verbindung sofort zu verschicken (api/live).
func (sr *statusRecorder) Unwrap() http.ResponseWriter { return sr.ResponseWriter }

// SlogRequestLogger protokolliert die Anfragen: ohne Schlüssel aus Links und mit gekürzter
// Internetadresse.
func SlogRequestLogger(trustProxy bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			beginn := time.Now()
			antwort := &statusRecorder{ResponseWriter: w, statusCode: http.StatusOK}
			next.ServeHTTP(antwort, r)
			if unwichtig(r.URL.Path, antwort.statusCode) {
				return
			}
			wie := stufe(antwort.statusCode)
			if r.Context().Err() != nil {
				wie = slog.LevelInfo // Der Browser hat die Anfrage beendet, die Antwort sieht niemand mehr.
			}
			slog.Log(r.Context(), wie, "Anfrage",
				"method", r.Method,
				"path", RedactPath(r.URL.Path),
				"status", antwort.statusCode,
				"duration_ms", time.Since(beginn).Milliseconds(),
				"client_ip", MaskIP(GetClientIP(r, trustProxy)),
			)
		})
	}
}

// unwichtig: die Selbstprüfung, die Docker alle 30 Sekunden aufruft, und die Programmdateien, von denen
// jede Seite Dutzende lädt, solange sie da sind.
func unwichtig(pfad string, status int) bool {
	return pfad == "/api/health" || (strings.HasPrefix(pfad, "/_app/") && status < http.StatusBadRequest)
}

func stufe(status int) slog.Level {
	switch {
	case status >= 500:
		return slog.LevelError
	case status >= 400:
		return slog.LevelWarn
	default:
		return slog.LevelInfo
	}
}
