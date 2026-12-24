// handler_security.go – Kopfzeilen, die den Browser einschränken (CSP und Verwandte).
package auth

import (
	"crypto/sha256"
	"encoding/base64"
	"net/http"
)

// Inhaltsregeln ist die Content-Security-Policy: Der Browser lädt und startet nur, was von diesem Server
// kommt. Ein Skript, das in der Seite selbst steht, läuft nur, wenn es hier mit genau diesem Inhalt
// genannt ist; eingeschleuster Text läuft nie.
func Inhaltsregeln(skripte ...string) string {
	erlaubt := ""
	for _, skript := range skripte {
		summe := sha256.Sum256([]byte(skript))
		erlaubt += " 'sha256-" + base64.StdEncoding.EncodeToString(summe[:]) + "'"
	}
	return "default-src 'self'; script-src 'self'" + erlaubt + "; style-src 'self' 'unsafe-inline'; " +
		"font-src 'self'; img-src 'self' data: blob:; connect-src 'self'; frame-ancestors 'none'; " +
		"object-src 'none'; base-uri 'self'; form-action 'self'"
}

// SecurityHeaders setzt die Kopfzeilen für jede Antwort.
func (h *Handler) SecurityHeaders(next http.Handler) http.Handler {
	regeln := Inhaltsregeln()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", regeln)
		w.Header().Set("X-Frame-Options", "DENY") // keine fremde Seite darf Schul-Orga einrahmen
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		if h.nurHTTPS(r) {
			w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		next.ServeHTTP(w, r)
	})
}
