// task_search_pagination.go – Paginierung der Aufgabensuche.
//
// Berechnet OFFSET/LIMIT und Gesamtseitenzahl.
package store

import (
	"fmt"

	"schul-orga/backend/internal/domain"
)

// paginationMeta berechnet Paging-Infos und Offset. page und limit sind mindestens 1; wie viele Anträge
// eine Anfrage höchstens bekommt, steht nur an einer Stelle (api/tasks/task_read.go).
func paginationMeta(totalItems, page, limit int) (domain.PaginationMeta, int) {
	offset := (page - 1) * limit
	lastPage := max(1, (totalItems+limit-1)/limit)

	return domain.PaginationMeta{
		CurrentPage: page,
		LastPage:    lastPage,
		PerPage:     limit,
		TotalItems:  totalItems,
	}, offset
}

// countTasksQuery zählt alle Treffer. whereSQL besteht nur aus festen Bausteinen (buildTaskFilterSQL).
func countTasksQuery(whereSQL string) string {
	return "SELECT COUNT(*) FROM tasks " + whereSQL
}

// selectTasksQuery baut die finale SELECT-Query für die Pagination.
func selectTasksQuery(whereSQL, orderBy string, argCount int) string {
	return `
        SELECT ` + taskSelectFields + `
        FROM tasks
    ` + whereSQL + `
        ORDER BY ` + orderBy + `
        LIMIT $` + fmt.Sprintf("%d", argCount+1) + ` OFFSET $` + fmt.Sprintf("%d", argCount+2) + `
    `
}
