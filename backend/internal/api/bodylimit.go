// bodylimit.go – Request-Body-Größenbeschränkung.
//
// Middleware zum Begrenzen der maximalen Request-Body-Größe.
package api

import (
	"net/http"
	"strings"
)

// BodyLimit begrenzt JSON-Request-Bodies, um DoS durch große Payloads zu verhindern.
// Es wird nur auf Anfragen angewendet, deren Content-Type mit application/json beginnt.
// exemptedPaths erlaubt Ausnahmen für multipart/form-data Requests (z.B. Uploads),
// bei denen das Limit nicht angewendet werden soll.
func BodyLimit(maxBytes int64, exemptedPaths []string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ct := strings.ToLower(r.Header.Get("Content-Type"))

			// Standardmäßig Limit anwenden
			shouldLimit := true

			// Wenn Multipart: Prüfen ob Pfad ausgenommen ist
			if strings.HasPrefix(ct, "multipart/form-data") {
				for _, path := range exemptedPaths {
					// Wenn Pfad übereinstimmt (Prefix), KEIN Limit hier anwenden
					// (Upload-Handler haben eigene Limits)
					if strings.HasPrefix(r.URL.Path, path) {
						shouldLimit = false
						break
					}
				}
			}

			if shouldLimit {
				r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
			}

			next.ServeHTTP(w, r)
		})
	}
}
