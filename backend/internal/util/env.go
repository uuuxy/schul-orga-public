// env.go – zentrale Erkennung der Laufzeitumgebung.
package util

import "strings"

// IsProduction meldet, ob der ENV-Wert eine Produktionsumgebung bezeichnet.
// Akzeptiert "production" und "prod" in beliebiger Groß-/Kleinschreibung,
// damit sicherheitsrelevante Prüfungen nicht an der Schreibweise scheitern.
func IsProduction(env string) bool {
	e := strings.ToLower(strings.TrimSpace(env))
	return e == "production" || e == "prod"
}
