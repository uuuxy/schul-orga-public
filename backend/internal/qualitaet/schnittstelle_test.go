package qualitaet

// Die Typen der Oberfläche entstehen aus den Go-Strukturen, die der Server verschickt. Ist
// frontend/src/lib/models/api.gen.ts veraltet, schreibt dieser Test sie neu und wird einmal rot:
// Was sich geändert hat, zeigt danach svelte-check an jeder Stelle, die es benutzt.

import (
	"cmp"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const typendatei = "../../../frontend/src/lib/models/api.gen.ts"

// ordnerJePaket: wo Antworten definiert sind.
var ordnerJePaket = map[string]string{
	"domain": "../domain", "api": "../api", "auth": "../api/auth", "kollegium": "../api/kollegium", "tasks": "../api/tasks",
	"approvals": "../api/approvals",
}

// antworten: was verschickt wird, je Go-Typ sein Name in der Oberfläche. Was darin steckt, kommt von
// selbst mit.
var antworten = map[string]string{
	"auth.AuthCheckResponse": "AuthCheckResponse", "tasks.Eingereicht": "Eingereicht", "approvals.Stelle": "Stelle",
	"kollegium.abgleichAntwort": "Kollegiumsimport",
	"api.ablaufAntwort":         "Ablauf", "api.einsatzwuenscheAntwort": "MeineEinsatzwuensche",
	"api.faecherImportAntwort": "Faecherimport", "api.klassenAntwort": "Klassenliste", "api.meinUnterricht": "MeinUnterricht",
	"api.phasenstand": "Phasenstand", "api.planungslehrkraftAntwort": "Planungslehrkraft", "api.versandAntwort": "Versand",
	"api.weiterfuehren": "Folgeklasse", "domain.Fortschreibung": "Fortschreibung", "domain.MatrixData": "MatrixData",
	"domain.Vorschlag": "Vorschlag", "domain.Wish": "Wish", "domain.Zuteilung": "Zuteilung",
	"domain.Category": "Category", "domain.Mailstau": "Mailstau", "domain.Department": "Department",
	"tasks.TaskListResponse": "Antragsliste", "tasks.DuplicateCheckResponse": "Aehnliche", "tasks.zweigtermineAntwort": "Zweigtermine",
	"domain.BeteiligtenTaskDTO": "AntragFuerBeteiligte", "domain.FormularDTO": "AntragFormular", "tasks.sammelantwort": "Sammelantwort",
}

// umbenannt: Teile, deren Name in der Oberfläche schon eine Antwort trägt oder zu knapp ist.
var umbenannt = map[string]string{
	"domain.Planungslehrkraft": "LehrkraftMitAngaben", "api.unterricht": "Unterrichtszeile", "tasks.zweig": "Zweig",
	"domain.BeteiligungDTO": "Beteiligung", "domain.PublicTaskDTO": "AntragOhneInternes", "domain.Schultermin": "Termin",
}

type quelltext struct {
	typen     map[string]*ast.TypeSpec
	kommentar map[string]string
	konstante map[string][]string // benannter Text → seine Werte
	fertig    map[string]string
}

func TestTypenDerSchnittstelle(t *testing.T) {
	q := leseQuelltext(t)
	for _, name := range slices.Sorted(schluessel(antworten)) {
		q.benannt(name)
	}
	var b strings.Builder
	b.WriteString("// Erzeugt aus den Go-Strukturen des Servers von backend/internal/qualitaet/schnittstelle_test.go.\n// Nicht von Hand ändern.\n")
	for _, name := range slices.Sorted(schluessel(q.fertig)) {
		b.WriteString("\n" + q.fertig[name] + "\n")
	}
	vorher, _ := os.ReadFile(typendatei)
	if string(vorher) == b.String() {
		return
	}
	if err := os.WriteFile(typendatei, []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Error("api.gen.ts war veraltet und ist neu geschrieben. Bitte „pnpm check“ laufen lassen und die Datei mit aufnehmen.")
}

func schluessel[W any](m map[string]W) func(yield func(string) bool) {
	return func(yield func(string) bool) {
		for k := range m {
			if !yield(k) {
				return
			}
		}
	}
}

func leseQuelltext(t *testing.T) *quelltext {
	t.Helper()
	q := &quelltext{typen: map[string]*ast.TypeSpec{}, kommentar: map[string]string{}, konstante: map[string][]string{}, fertig: map[string]string{}}
	for paket, ordner := range ordnerJePaket {
		dateien, err := filepath.Glob(filepath.Join(ordner, "*.go"))
		if err != nil || len(dateien) == 0 {
			t.Fatalf("%s: keine Dateien (%v)", ordner, err)
		}
		for _, datei := range dateien {
			if strings.HasSuffix(datei, "_test.go") {
				continue
			}
			f, err := parser.ParseFile(token.NewFileSet(), datei, nil, parser.ParseComments)
			if err != nil {
				t.Fatal(err)
			}
			for _, d := range f.Decls {
				if g, ok := d.(*ast.GenDecl); ok {
					q.merke(paket, g)
				}
			}
		}
	}
	return q
}

func (q *quelltext) merke(paket string, g *ast.GenDecl) {
	for _, s := range g.Specs {
		switch s := s.(type) {
		case *ast.TypeSpec:
			q.typen[paket+"."+s.Name.Name] = s
			q.kommentar[paket+"."+s.Name.Name] = cmp.Or(satz(s.Doc), satz(g.Doc))
		case *ast.ValueSpec:
			typ, benannt := s.Type.(*ast.Ident)
			if g.Tok != token.CONST || !benannt || len(s.Values) != 1 {
				continue
			}
			if wert, ok := s.Values[0].(*ast.BasicLit); ok && wert.Kind == token.STRING {
				q.konstante[paket+"."+typ.Name] = append(q.konstante[paket+"."+typ.Name], wert.Value)
			}
		}
	}
}

func satz(c *ast.CommentGroup) string { return strings.Join(strings.Fields(c.Text()), " ") }

// benannt schreibt einen Typ des Servers einmal hin und liefert seinen Namen in der Oberfläche.
func (q *quelltext) benannt(name string) string {
	typ, da := q.typen[name]
	if !da {
		panic("unbekannter Typ " + name)
	}
	paket, kurz, _ := strings.Cut(name, ".")
	ts := cmp.Or(antworten[name], umbenannt[name], kurz)
	if _, fertig := q.fertig[ts]; fertig {
		return ts
	}
	q.fertig[ts] = "" // gegen Schleifen
	kopf := ""
	if k := q.kommentar[name]; k != "" {
		kopf = "/** " + k + " */\n"
	}
	if st, ok := typ.Type.(*ast.StructType); ok {
		q.fertig[ts] = kopf + q.struktur(paket, ts, st)
		return ts
	}
	werte := q.konstante[name]
	inhalt := q.ts(paket, typ.Type)
	if len(werte) > 0 {
		inhalt = strings.Join(werte, " | ")
	}
	q.fertig[ts] = kopf + "export type " + ts + " = " + inhalt + ";"
	return ts
}

func (q *quelltext) struktur(paket, name string, st *ast.StructType) string {
	var erbt []string
	var felder strings.Builder
	for _, f := range st.Fields.List {
		if len(f.Names) == 0 {
			erbt = append(erbt, q.ts(paket, f.Type))
			continue
		}
		if f.Tag == nil {
			continue
		}
		tag, _ := strconv.Unquote(f.Tag.Value)
		feld, weiteres, _ := strings.Cut(reflect.StructTag(tag).Get("json"), ",")
		if feld == "" || feld == "-" {
			continue
		}
		typ := q.ts(paket, f.Type)
		if strings.Contains(weiteres, "omitempty") {
			feld, typ = feld+"?", strings.TrimSuffix(typ, " | null")
		}
		if k := cmp.Or(satz(f.Doc), satz(f.Comment)); k != "" {
			fmt.Fprintf(&felder, "    /** %s */\n", k)
		}
		fmt.Fprintf(&felder, "    %s: %s;\n", feld, typ)
	}
	kopf := "export interface " + name
	if len(erbt) > 0 {
		kopf += " extends " + strings.Join(erbt, ", ")
	}
	return kopf + " {\n" + felder.String() + "}"
}

var einfach = map[string]string{
	"string": "string", "bool": "boolean", "int": "number", "int64": "number", "float64": "number", "any": "unknown",
}

func (q *quelltext) ts(paket string, typ ast.Expr) string {
	switch typ := typ.(type) {
	case *ast.StarExpr:
		return q.ts(paket, typ.X) + " | null"
	case *ast.ArrayType:
		if teil := q.ts(paket, typ.Elt); strings.Contains(teil, " ") {
			return "(" + teil + ")[]"
		} else {
			return teil + "[]"
		}
	case *ast.MapType:
		return "Record<string, " + q.ts(paket, typ.Value) + ">"
	case *ast.SelectorExpr:
		if name := typ.X.(*ast.Ident).Name + "." + typ.Sel.Name; name != "time.Time" {
			return q.benannt(name)
		}
		return "string"
	case *ast.Ident:
		if ts, ok := einfach[typ.Name]; ok {
			return ts
		}
		return q.benannt(paket + "." + typ.Name)
	default:
		panic(fmt.Sprintf("%T kennt der Generator nicht", typ))
	}
}
