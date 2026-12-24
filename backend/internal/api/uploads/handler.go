// Package uploads nimmt die Anhänge der Anträge an und gibt sie an alle heraus, die den Antrag sehen.
package uploads

import (
	"schul-orga/backend/internal/config"
	"schul-orga/backend/internal/store"
)

// Handler bedient die Anhänge.
type Handler struct {
	store  store.TaskWriter
	config *config.Config
}

// NewHandler verbindet den Handler mit der Datenbank und dem Upload-Verzeichnis.
func NewHandler(repo store.TaskWriter, cfg *config.Config) *Handler {
	return &Handler{store: repo, config: cfg}
}
