// string_utils.go – String-Hilfsfunktionen.
//
// Enthält Normalisierungs- und Konvertierungsfunktionen für Strings.
package util

import "strings"

// NormalizeClass removes leading zeros from class numbers (e.g. "05f" -> "5f", "09a" -> "9a")
// It handles comma-separated lists as well (e.g. "05f, 06a" -> "5f, 6a")
func NormalizeClass(input string) string {
	parts := strings.Split(input, ",")
	for i, part := range parts {
		part = strings.TrimSpace(part)
		// Remove all leading zeros (005 -> 5, 05 -> 5)
		for strings.HasPrefix(part, "0") && len(part) > 1 && part[1] >= '0' && part[1] <= '9' {
			part = part[1:]
		}
		parts[i] = part
	}
	return strings.Join(parts, ", ")
}
