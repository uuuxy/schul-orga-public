// handler.go – Task-Handler-Initialisierung.
//
// Erstellt den zentralen Handler für alle Aufgaben-Endpunkte.
package tasks

import (
	"sync"

	"schul-orga/backend/internal/api/live"
	"schul-orga/backend/internal/config"
	"schul-orga/backend/internal/mail"
	"schul-orga/backend/internal/store"
)

// Handler verwaltet aufgabenbezogene Endpunkte
type Handler struct {
	store    store.Repository
	notifier mail.Notifier
	config   *config.Config
	live     Live
	meldeMu  sync.Mutex    // ein Lauf des Melders zur Zeit (melder.go)
	anstoss  chan struct{} // weckt den Melder
}

// Live meldet offenen Fenstern, dass sich etwas geändert hat (live.Hub).
type Live interface {
	AnAlle(live.Ereignis)
	AnAdressen([]string, live.Ereignis)
}

// NewHandler erstellt einen neuen Tasks-Handler
func NewHandler(repo store.Repository, notifier mail.Notifier, cfg *config.Config, hub Live) *Handler {
	return &Handler{
		store:    repo,
		notifier: notifier,
		config:   cfg,
		live:     hub,
		anstoss:  make(chan struct{}, 1),
	}
}

// Geaendert ruft, wer etwas an einem Antrag geändert hat: Offene Listen laden neu, und der Melder
// verschickt, was dazu zu melden ist.
func (h *Handler) Geaendert() {
	h.meldenAnstossen()
	h.live.AnAlle(live.Ereignis{Art: live.Antraege})
}
