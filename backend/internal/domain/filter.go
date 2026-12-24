// filter.go – Filter der Antragsliste.
package domain

// TaskFilter sagt, welche Anträge eine Liste enthält und in welcher Reihenfolge. Leere Felder
// schränken nichts ein.
type TaskFilter struct {
	Archiv          bool // die Anträge im Archiv statt der laufenden
	Status          TaskStatus
	SearchQuery     string // Wortanfänge aus Titel, Kürzel, Klasse und E-Mail; alle müssen vorkommen
	DateFrom        string // Termin ab diesem Tag (JJJJ-MM-TT)
	DateTo          string // Termin bis zu diesem Tag, einschließlich
	Category        string
	NurSchultermine bool   // nur Kategorien, deren Anträge Schultermine sind (Einstellungen)
	SortBy          string // „created_at“ oder „due_date“ (Vorgabe)
	SortOrder       string // „asc“ oder „desc“
	SkipCounts      bool   // ohne Gesamtzahl
}
