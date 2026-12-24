// melder.go – Meldungen folgen dem Protokoll (docs/ERLEDIGT.md, Schritt 8): Jedes Ereignis im
// Verlauf legt eine offene Meldung an (Trigger, Migration 054). Der Melder arbeitet sie ab: die
// Live-Aktualisierung an alle Betroffenen (domain.Betroffene), Mails an die, die das Ereignis
// angeht (domain.MeldungenZu), und schließt sie dann. Kein Handler verschickt selbst Mails zu
// einem Antrag; wer etwas ändert, stößt den Melder nur an (meldenAnstossen, über die
// Live-Aktualisierung des Eingangs). Ohne Anstoß läuft er alle 15 Sekunden, so gehen auch
// Meldungen aus einem abgebrochenen Lauf noch hinaus.
package tasks

import (
	"context"
	"log/slog"
	"time"

	"schul-orga/backend/internal/api/live"
	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/util"
)

const (
	melderTakt   = 15 * time.Second
	melderStapel = 100
)

// MelderStarten lässt den Melder im Hintergrund laufen, bis ctx endet.
func (h *Handler) MelderStarten(ctx context.Context) {
	util.ImHintergrund(ctx, "Melder", func(ctx context.Context) {
		takt := time.NewTicker(melderTakt)
		defer takt.Stop()
		for {
			h.MeldungenVersenden(ctx)
			select {
			case <-ctx.Done():
				return
			case <-h.anstoss:
			case <-takt.C:
			}
		}
	})
}

// meldenAnstossen weckt den Melder. Wartet schon ein Anstoß, genügt der.
func (h *Handler) meldenAnstossen() {
	select {
	case h.anstoss <- struct{}{}:
	default:
	}
}

// MeldungenVersenden verschickt die offenen Meldungen, älteste zuerst, nie zwei Läufe zugleich.
// Schlägt eine Mail fehl, bleibt ihre Meldung offen und kommt im nächsten Lauf wieder dran.
func (h *Handler) MeldungenVersenden(ctx context.Context) {
	h.meldeMu.Lock()
	defer h.meldeMu.Unlock()
	for {
		offen, err := h.store.OffeneMeldungen(ctx, melderStapel)
		if err != nil {
			slog.Error("Offene Meldungen nicht geladen", "error", err)
			return
		}
		antraege, err := h.antraegeZu(ctx, offen)
		if err != nil {
			slog.Error("Anträge zu den Meldungen nicht geladen", "error", err)
			return
		}
		erledigt := 0
		for _, p := range offen {
			if h.melden(ctx, p, antraege[p.TaskID]) {
				erledigt++
			}
		}
		if erledigt < melderStapel {
			return
		}
	}
}

// antraegeZu lädt die Anträge der Meldungen, samt Beteiligungen, je einmal.
func (h *Handler) antraegeZu(ctx context.Context, offen []domain.Protokolleintrag) (map[int]*domain.Task, error) {
	ids := []int{}
	nachID := map[int]*domain.Task{}
	for _, p := range offen {
		if _, da := nachID[p.TaskID]; !da {
			nachID[p.TaskID] = nil
			ids = append(ids, p.TaskID)
		}
	}
	if len(ids) == 0 {
		return nachID, nil
	}
	antraege, err := h.store.GetTasksByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	for i := range antraege {
		nachID[antraege[i].ID] = &antraege[i]
	}
	return nachID, nil
}

// melden meldet ein Ereignis live allen Betroffenen („Meine Anträge“, „Meine Freigaben“ laden
// neu), verschickt seine Mails und schließt seine Meldung. Gibt es den Antrag nicht mehr, ist
// nichts zu melden.
func (h *Handler) melden(ctx context.Context, p domain.Protokolleintrag, antrag *domain.Task) bool {
	if antrag != nil {
		h.live.AnAdressen(domain.Betroffene(antrag), live.Ereignis{Art: live.AntragGeaendert})
		links := map[int]string{} // Person und Vertretung bekommen in der Anfrage denselben Link
		for _, m := range domain.MeldungenZu(p.Ereignis, antrag) {
			if err := h.mailZu(ctx, p.Ereignis, antrag, m, links); err != nil {
				slog.Error("Meldung nicht verschickt", "ereignis", p.Nr, "art", p.Art, "task_id", p.TaskID, "error", err)
				return false
			}
		}
	}
	if err := h.store.Gemeldet(ctx, p.Nr); err != nil {
		slog.Error("Meldung nicht geschlossen", "ereignis", p.Nr, "error", err)
		return false
	}
	return true
}
