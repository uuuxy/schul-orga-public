// Package qualitaet hält Hausregeln als Tests fest (Ratschen), übernommen aus der Bibliothek
// (docs/ERLEDIGT.md, Schritt 2b). Eine Ratsche führt den heutigen Bestand als Liste, die nur
// schrumpfen darf; alles Neue muss die Regel erfüllen.
package qualitaet

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"io/fs"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/uudashr/gocognit"
)

// komplexitaetsGrenze ist die Schwelle von SonarQube go:S3776: Gemeldet wird ab 16.
const komplexitaetsGrenze = 15

// modulWurzel ist backend/, von diesem Paket aus gesehen.
var modulWurzel = filepath.Join("..", "..")

// Reparatur bei Rot: zusammenhängende Prüfungen in einen Helfer ziehen, der die Antwort selbst
// schreibt. Liefert ein Handler eine Closure, deren Rumpf als Methode führen: In der Closure
// kostet jede Prüfung 2, in der Methode 1.
func TestKomplexitaet_Ratsche(t *testing.T) {
	gemessen := messeModul(t)
	if len(gemessen) < 500 {
		t.Fatalf("nur %d Funktionen gemessen – der Sammler greift nicht mehr", len(gemessen))
	}
	neu, gewachsen, ueberholt := vergleiche(gemessen, komplexitaetsBestand)
	melde(t, neu, "Funktion(en) neu über der Grenze von %d (Cognitive Complexity, SonarQube go:S3776) – "+
		"aufteilen statt in den Bestand eintragen")
	melde(t, gewachsen, "Funktion(en) im Bestand sind komplexer geworden (Grenze %d) – der Bestand ist kein Freibrief")
	melde(t, ueberholt, "Bestandseintrag/-einträge überholt (Grenze %d) – Zahl senken oder austragen")
}

func melde(t *testing.T, zeilen []string, text string) {
	t.Helper()
	if len(zeilen) == 0 {
		return
	}
	sort.Strings(zeilen)
	t.Errorf("%d "+text+":\n  %s", len(zeilen), komplexitaetsGrenze, strings.Join(zeilen, "\n  "))
}

// vergleiche prüft die Messung gegen den Bestand (Schlüssel: "datei funktion").
func vergleiche(gemessen map[string]int, bestand map[string]int) (neu, gewachsen, ueberholt []string) {
	for name, wert := range gemessen {
		erlaubt, bekannt := bestand[name]
		switch {
		case wert > komplexitaetsGrenze && !bekannt:
			neu = append(neu, fmt.Sprintf("%s: %d", name, wert))
		case bekannt && wert > erlaubt:
			gewachsen = append(gewachsen, fmt.Sprintf("%s: %d → %d", name, erlaubt, wert))
		}
	}
	for name, erlaubt := range bestand {
		wert, da := gemessen[name]
		if !da || wert <= komplexitaetsGrenze || wert < erlaubt {
			ueberholt = append(ueberholt, fmt.Sprintf("%s: Bestand %d, gemessen %d", name, erlaubt, wert))
		}
	}
	return neu, gewachsen, ueberholt
}

// messeModul misst alle Produktionsfunktionen unter backend/ (ohne Tests).
func messeModul(t *testing.T) map[string]int {
	t.Helper()
	gemessen := map[string]int{}
	fset := token.NewFileSet()
	err := filepath.WalkDir(modulWurzel, func(pfad string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if name := d.Name(); name == "testdata" || name == "node_modules" || (strings.HasPrefix(name, ".") && pfad != modulWurzel) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(pfad, ".go") || strings.HasSuffix(pfad, "_test.go") {
			return nil
		}
		funktionen, err := messeKomplexitaet(fset, pfad, nil)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(modulWurzel, pfad)
		for _, f := range funktionen {
			gemessen[filepath.ToSlash(rel)+" "+f.name] = max(gemessen[filepath.ToSlash(rel)+" "+f.name], f.wert)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return gemessen
}

type gemesseneFunktion struct {
	name string
	wert int
}

// messeKomplexitaet misst jede Funktionsdeklaration und jedes Funktionsliteral auf Paketebene
// einer Datei; quelle wie bei parser.ParseFile. Gemessen wird die Deklaration selbst und nicht
// über gocognit.ComplexityStats: Das überginge eine Funktion mit `//gocognit:ignore`.
func messeKomplexitaet(fset *token.FileSet, pfad string, quelle any) ([]gemesseneFunktion, error) {
	// Mit Namensauflösung: Sonst hält gocognit den Aufruf einer gleichnamigen Funktion für
	// Rekursion und zählt einen Punkt zu viel.
	datei, err := parser.ParseFile(fset, pfad, quelle, parser.ParseComments)
	if err != nil {
		return nil, err
	}
	var gemessen []gemesseneFunktion
	for _, decl := range datei.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			gemessen = append(gemessen, gemesseneFunktion{funktionsName(d), gocognit.Complexity(d)})
		case *ast.GenDecl:
			gemessen = append(gemessen, literaleAufPaketebene(d)...)
		}
	}
	return gemessen, nil
}

func funktionsName(d *ast.FuncDecl) string {
	if d.Recv != nil && len(d.Recv.List) > 0 {
		return "(" + types.ExprString(d.Recv.List[0].Type) + ")." + d.Name.Name
	}
	return d.Name.Name
}

// literaleAufPaketebene misst Funktionsliterale in var-Deklarationen; ein Literal im Literal
// zählt in dessen Wert mit.
func literaleAufPaketebene(d *ast.GenDecl) []gemesseneFunktion {
	var gemessen []gemesseneFunktion
	for _, spec := range d.Specs {
		vs, ok := spec.(*ast.ValueSpec)
		if !ok {
			continue
		}
		for i, wert := range vs.Values {
			name := "Literal in " + vs.Names[min(i, len(vs.Names)-1)].Name
			ast.Inspect(wert, func(n ast.Node) bool {
				lit, ok := n.(*ast.FuncLit)
				if !ok {
					return true
				}
				fn := &ast.FuncDecl{Name: ast.NewIdent(name), Type: lit.Type, Body: lit.Body}
				gemessen = append(gemessen, gemesseneFunktion{name, gocognit.Complexity(fn)})
				return false
			})
		}
	}
	return gemessen
}

// Gegenprobe am Messer: die Grenze selbst, Methoden, Literale auf Paketebene und der Aufruf
// einer gleichnamigen Funktion, der keine Rekursion ist. Misst er hier falsch, wäre die
// Ratsche oben wertlos grün.
func TestKomplexitaet_MesserMisstDieFormen(t *testing.T) {
	bedingungen := func(n int) string { return strings.Repeat("\tif a {\n\t}\n", n) }
	quelle := "package p\n" +
		"func anDerGrenze(a bool) {\n" + bedingungen(15) + "}\n" +
		"func darueber(a bool) {\n" + bedingungen(16) + "}\n" +
		"func (s *Server) methode(a bool) {\n" + bedingungen(16) + "}\n" +
		"var paketebene = func(a bool) {\n" + bedingungen(16) + "}\n" +
		"func gleicherName(a bool) bool { return a }\n" +
		"func (s *Server) gleicherName(a bool) bool { return gleicherName(a) }\n"
	gemessen, err := messeKomplexitaet(token.NewFileSet(), "probe.go", quelle)
	if err != nil {
		t.Fatal(err)
	}
	var ist []string
	for _, f := range gemessen {
		ist = append(ist, fmt.Sprintf("%s=%d", f.name, f.wert))
	}
	soll := "anDerGrenze=15|darueber=16|(*Server).methode=16|Literal in paketebene=16|gleicherName=0|(*Server).gleicherName=0"
	if strings.Join(ist, "|") != soll {
		t.Errorf("Messer misst\n  %s\nerwartet\n  %s", strings.Join(ist, "|"), soll)
	}
}
