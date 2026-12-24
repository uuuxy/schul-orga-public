// Package approvals: die Stellen an einem Antrag. Die Schulleitung beteiligt sie (stellen.go), sie
// antworten angemeldet unter „Meine Freigaben“ (freigaben.go) oder über den Link aus der Mail
// (link.go).
package approvals

import (
	"schul-orga/backend/internal/api/tasks"
	"schul-orga/backend/internal/api/uploads"
	"schul-orga/backend/internal/store"
)

type Handler struct {
	store    store.Repository
	antraege *tasks.Handler
	anhaenge *uploads.Handler // liefert die Dateien zum Link einer Stelle
}

func NewHandler(repo store.Repository, antraege *tasks.Handler, anhaenge *uploads.Handler) *Handler {
	return &Handler{store: repo, antraege: antraege, anhaenge: anhaenge}
}
