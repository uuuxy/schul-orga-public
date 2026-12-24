// schoolyear.go – Schuljahr-Berechnung.
//
// Einzige kanonische Implementierung der Schuljahr-Logik im Backend.
// Format: "25/26" (Kurzjahr). Schwellwert: August.
package util

import (
	"fmt"
	"regexp"
	"time"
)

// CurrentSchoolYear berechnet das aktuelle Schuljahr dynamisch.
// Vor August → vorheriges/aktuelles Kalenderjahr (z.B. Mai 2026 → "25/26").
// Ab August → aktuelles/nächstes (z.B. Sept 2026 → "26/27").
func CurrentSchoolYear() string {
	now := time.Now()
	y := now.Year()
	if now.Month() < time.August {
		return fmt.Sprintf("%02d/%02d", (y-1)%100, y%100)
	}
	return fmt.Sprintf("%02d/%02d", y%100, (y+1)%100)
}

// Vorjahr liefert das Schuljahr davor: "26/27" → "25/26". Unlesbares bleibt, wie es ist.
func Vorjahr(jahr string) string {
	var von, bis int
	if _, err := fmt.Sscanf(jahr, "%d/%d", &von, &bis); err != nil {
		return jahr
	}
	return fmt.Sprintf("%02d/%02d", (von+99)%100, (bis+99)%100)
}

// Folgejahr liefert das Schuljahr danach: "26/27" → "27/28". Unlesbares bleibt, wie es ist.
func Folgejahr(jahr string) string {
	var von, bis int
	if _, err := fmt.Sscanf(jahr, "%d/%d", &von, &bis); err != nil {
		return jahr
	}
	return fmt.Sprintf("%02d/%02d", (von+1)%100, (bis+1)%100)
}

var schuljahrMuster = regexp.MustCompile(`^\d{2}/\d{2}$`)

// IstSchuljahr prüft das Format JJ/JJ mit zwei aufeinanderfolgenden Jahren.
func IstSchuljahr(jahr string) bool {
	if !schuljahrMuster.MatchString(jahr) {
		return false
	}
	var von, bis int
	_, err := fmt.Sscanf(jahr, "%d/%d", &von, &bis)
	return err == nil && bis == (von+1)%100
}
