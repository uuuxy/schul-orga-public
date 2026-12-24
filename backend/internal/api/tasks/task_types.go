// task_types.go – Typdefinitionen für das Task-Modul.
//
// Enthält Request-, Response- und Listen-Strukturen für Aufgaben.
package tasks

import "schul-orga/backend/internal/domain"

// Eingereicht: der gespeicherte Antrag. Bekannt ist er, wenn ihn dieselbe Einreichung schon einmal
// brachte und nur die Antwort verloren ging (domain.ErrSchonEingereicht).
type Eingereicht struct {
	ID      int  `json:"id"`
	Bekannt bool `json:"bekannt"`
}

type TaskListResponse struct {
	Data   []domain.Task         `json:"data"`
	Meta   domain.PaginationMeta `json:"meta"`
	Counts map[string]int        `json:"counts"`
}

type DuplicateCheckResponse struct {
	SimilarTasks []domain.PublicTaskDTO `json:"similar_tasks"`
}

type PublicTaskResponse struct {
	Task domain.PublicTaskDTO `json:"task"`
}
