// task_search_filters.go – SQL-Filterbau für die Aufgabensuche.
//
// Baut dynamische WHERE-Klauseln und ORDER BY aus Filterparametern.
package store

import (
	"fmt"
	"strings"

	"schul-orga/backend/internal/domain"
)

// bedingungen sammelt die Bedingungen der WHERE-Klausel und ihre Argumente.
type bedingungen struct {
	sql  []string
	args []interface{}
}

// mit hängt eine Bedingung mit einem Argument an; %d in sql wird dessen Nummer ($1, $2 …).
func (b *bedingungen) mit(sql string, arg interface{}) {
	b.args = append(b.args, arg)
	b.sql = append(b.sql, fmt.Sprintf(sql, len(b.args)))
}

// buildTaskFilterSQL baut WHERE-Klausel und Argumente für Task-Filter.
func buildTaskFilterSQL(filter domain.TaskFilter) (string, []interface{}) {
	b := &bedingungen{sql: []string{"archived_at IS NULL"}}
	if filter.Archiv {
		b.sql[0] = "archived_at IS NOT NULL"
	}
	if filter.Status != "" {
		b.mit("status = $%d", filter.Status)
	}
	if suche := tsQueryAus(filter.SearchQuery); suche != "" {
		b.mit("search_vector @@ to_tsquery('simple', $%d)", suche)
	}
	if filter.DateFrom != "" {
		b.mit("due_date >= $%d", filter.DateFrom)
	}
	if filter.DateTo != "" {
		b.mit("due_date < $%d::date + 1", filter.DateTo) // der letzte Tag gehört dazu
	}
	if filter.Category != "" {
		b.mit("category = $%d", filter.Category)
	}
	if filter.NurSchultermine {
		b.sql = append(b.sql, "category IN (SELECT name FROM categories WHERE schultermin)")
	}
	return "WHERE " + strings.Join(b.sql, " AND "), b.args
}

// tsQueryAus macht aus den Suchwörtern eine Präfixsuche über Titel, Kürzel, Klasse und E-Mail, in
// der alle vorkommen müssen. Die einfache Konfiguration ('simple') vergleicht ohne Wortstämme.
// Eine E-Mail-Adresse steht im Index als ein Wort; gesucht wird mit dem Teil vor dem @, damit sie
// schon beim Tippen gefunden wird. Leer: nichts zu suchen, etwa nur Sonderzeichen.
func tsQueryAus(suche string) string {
	var teile []string
	for _, wort := range strings.Fields(suche) {
		wort, _, _ = strings.Cut(wort, "@")
		if wort = tsQueryZeichen.Replace(wort); strings.Trim(wort, "'") != "" {
			teile = append(teile, "'"+wort+"':*")
		}
	}
	return strings.Join(teile, " & ")
}

// tsQueryZeichen nimmt die Bedienzeichen der Suchsprache aus einem Wort (sonst könnte eine Eingabe
// die Abfrage verändern oder ungültig machen) und verdoppelt Anführungszeichen.
var tsQueryZeichen = strings.NewReplacer(
	"&", "", "|", "", "!", "", "(", "", ")", "", ":", "", "\\", "", "<", "", ">", "", "*", "", "'", "''",
)

// buildTaskOrderSQL baut die ORDER-BY-Klausel.
func buildTaskOrderSQL(filter domain.TaskFilter) string {
	orderBy := "due_date ASC, created_at DESC"

	switch filter.SortBy {
	case "created_at":
		order := "DESC"
		if filter.SortOrder == "asc" {
			order = "ASC"
		}
		orderBy = "created_at " + order
	case "due_date":
		order := "ASC"
		if filter.SortOrder == "desc" {
			order = "DESC"
		}
		orderBy = "due_date " + order + ", created_at DESC"
	}

	return orderBy
}
