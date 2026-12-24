package qualitaet

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// Hausregel „höchstens 200 Zeilen je Datei" (docs/OFFEN.md, Entscheidung vom 09.11.2026),
// fürs Backend wie im Frontend (frontend/src/lib/frontend-hygiene-dateigroesse.test.ts).
// Tests zählen nicht. Bei Rot aufteilen – nach Zuständigkeit, nicht nach Zeilenzahl.
const dateiGrenze = 200

// dateiBestand: Dateien, die am 09.11.2026 größer waren. Darf nur schrumpfen.
var dateiBestand = map[string]int{}

func TestDateigroesse_Ratsche(t *testing.T) {
	gemessen := zaehleZeilen(t)
	if len(gemessen) < 150 {
		t.Fatalf("nur %d Go-Dateien gefunden – der Sammler greift nicht mehr", len(gemessen))
	}
	var neu, gewachsen, ueberholt []string
	for pfad, zeilen := range gemessen {
		erlaubt, bekannt := dateiBestand[pfad]
		if zeilen > dateiGrenze && !bekannt {
			neu = append(neu, fmt.Sprintf("%s (%d)", pfad, zeilen))
		} else if bekannt && zeilen > erlaubt {
			gewachsen = append(gewachsen, fmt.Sprintf("%s: %d → %d", pfad, erlaubt, zeilen))
		}
	}
	for pfad, erlaubt := range dateiBestand {
		if zeilen, da := gemessen[pfad]; !da || zeilen <= dateiGrenze || zeilen < erlaubt {
			ueberholt = append(ueberholt, fmt.Sprintf("%s: Bestand %d, jetzt %d", pfad, erlaubt, zeilen))
		}
	}
	for _, f := range []struct {
		liste []string
		text  string
	}{
		{neu, "Datei(en) neu über 200 Zeilen – bitte aufteilen"},
		{gewachsen, "Datei(en) im Bestand weiter gewachsen – der Bestand ist kein Freibrief"},
		{ueberholt, "Bestand überholt – Zahl senken oder austragen"},
	} {
		if len(f.liste) > 0 {
			sort.Strings(f.liste)
			t.Errorf("%d %s:\n  %s", len(f.liste), f.text, strings.Join(f.liste, "\n  "))
		}
	}
}

// zaehleZeilen zählt wie `wc -l` je Produktionsdatei unter backend/.
func zaehleZeilen(t *testing.T) map[string]int {
	t.Helper()
	gemessen := map[string]int{}
	err := filepath.WalkDir(modulWurzel, func(pfad string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(pfad, ".go") || strings.HasSuffix(pfad, "_test.go") {
			return err
		}
		inhalt, err := os.ReadFile(pfad)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(modulWurzel, pfad)
		gemessen[filepath.ToSlash(rel)] = bytes.Count(inhalt, []byte("\n"))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return gemessen
}
