package qualitaet

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Hausregel: util.IsProduction() ist die einzige Stelle, die „production“ von „development“
// unterscheidet. Eine zweite kennt irgendwann eine Schreibweise nicht, die die erste kennt.
func TestNurEineProduktionserkennung(t *testing.T) {
	verdaechtig := regexp.MustCompile(`"(?i:prod|production)"`)
	for pfad := range zaehleZeilen(t) {
		inhalt, err := os.ReadFile(filepath.Join("..", "..", pfad))
		if err != nil {
			t.Fatal(err)
		}
		if verdaechtig.Match(inhalt) && !strings.HasSuffix(pfad, "internal/util/env.go") {
			t.Errorf("%s vergleicht selbst mit „production“, bitte util.IsProduction benutzen", pfad)
		}
	}
}
