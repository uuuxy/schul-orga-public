// http.go – Von welcher Adresse eine Anfrage kommt, und was kein Browser zwischenspeichern darf.
package util

import (
	"net"
	"net/http"
	"strings"
)

// GetClientIP liefert die Adresse, von der eine Anfrage kommt. Hinter dem eigenen Proxy (TRUST_PROXY)
// ist das der letzte Eintrag in X-Forwarded-For: Den hat der Proxy selbst angehängt. Alles davor und
// jeden anderen Kopf kann die Anfrage mitgebracht haben.
func GetClientIP(r *http.Request, trustProxy bool) string {
	if trustProxy {
		kette := strings.Split(strings.Join(r.Header.Values("X-Forwarded-For"), ","), ",")
		if adresse := strings.TrimSpace(kette[len(kette)-1]); adresse != "" {
			return adresse
		}
	}
	if adresse, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		return adresse
	}
	return r.RemoteAddr
}

// SetNoCacheHeaders: Diese Antwort soll kein Browser und kein Proxy aufheben.
func SetNoCacheHeaders(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate, max-age=0")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Expires", "0")
}
