// pagination.go – Paginierungs-Strukturen.
//
// Definiert Metadaten für seitenweise Ergebnisauslieferung.
package domain

// PaginationMeta enthält Paginierungs-Metadaten für Listenantworten
type PaginationMeta struct {
	CurrentPage int `json:"current_page"`
	LastPage    int `json:"last_page"`
	PerPage     int `json:"per_page"`
	TotalItems  int `json:"total_items"`
}

// PaginatedTasks ist die Antwortstruktur für paginierte Aufgabenlisten
type PaginatedTasks struct {
	Data []Task         `json:"data"`
	Meta PaginationMeta `json:"meta"`
}
