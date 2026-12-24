// redact.go – Schlüssel aus Pfaden entfernen, bevor sie im Protokoll landen.
//
// Freigabe- und Status-Links tragen ein Geheimnis im Pfad (Mails an die Stellen und an die
// Lehrkraft, siehe api/tasks/meldung_mail.go). Wer es kennt, antwortet als Stelle oder
// sieht den Antrag.
package util

import "strings"

// pfadeMitSchluessel sind die Pfade, deren Rest ein Schlüssel ist: die Seiten aus den Links
// und die Schnittstellen, die diese Seiten aufrufen.
var pfadeMitSchluessel = []string{
	"/approval/",
	"/status/",
	"/api/tasks/approve/",
	"/api/tasks/track/",
}

// RedactPath ersetzt den Schlüssel nach einem dieser Pfade durch [REDACTED].
func RedactPath(path string) string {
	for _, p := range pfadeMitSchluessel {
		if len(path) > len(p) && strings.HasPrefix(path, p) {
			return p + "[REDACTED]"
		}
	}
	return path
}
