package domain

import "strings"

// IstAdresse prüft grob, ob das eine E-Mail-Adresse ist: etwas vor und nach dem @, ohne Leerzeichen
// und Trenner. Ob es sie gibt, weiß nur der Mailserver.
func IstAdresse(s string) bool {
	name, rechner, ok := strings.Cut(s, "@")
	return ok && name != "" && rechner != "" && !strings.ContainsAny(s, " ,;")
}
