// strom.go – der Endpunkt GET /api/events: hält die Verbindung offen und schreibt die Ereignisse.
package live

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"schul-orga/backend/internal/api/common"
	"schul-orga/backend/internal/domain"
)

const (
	// lebenszeichen hält Proxys davon ab, eine stille Verbindung zu schließen.
	lebenszeichen = 30 * time.Second
	// laenge: Danach verbindet sich der Browser neu, und der Server prüft die Anmeldung und die
	// Rolle wieder.
	laenge = time.Hour
)

// Strom ist der Handler; wer nennt die angemeldete Person.
func (h *Hub) Strom(wer func(*http.Request) domain.Person) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		v, ok := h.Verbinden(wer(r))
		if !ok {
			common.RespondError(w, http.StatusTooManyRequests, "Schul-Orga ist bei Ihnen in zu vielen Fenstern offen. Bitte schließen Sie einige.")
			return
		}
		defer h.Trennen(v)

		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("X-Accel-Buffering", "no")
		s := strom{w: w, leitung: http.NewResponseController(w)}
		if s.schreiben(Ereignis{Art: "verbunden"}) != nil {
			return
		}

		s.folgen(r.Context(), v)
	}
}

type strom struct {
	w       http.ResponseWriter
	leitung *http.ResponseController
}

// folgen schreibt, was ankommt, bis eine Seite aufhört oder die Zeit um ist.
func (s strom) folgen(ctx context.Context, v *Verbindung) {
	takt := time.NewTicker(lebenszeichen)
	defer takt.Stop()
	ende := time.NewTimer(laenge)
	defer ende.Stop()
	for {
		var err error
		select {
		case e, offen := <-v.Ereignisse():
			if !offen {
				return
			}
			err = s.schreiben(e)
		case <-takt.C:
			err = s.roh(": da\n\n")
		case <-ende.C:
			return
		case <-ctx.Done():
			return
		}
		if err != nil {
			return
		}
	}
}

func (s strom) schreiben(e Ereignis) error {
	inhalt, err := json.Marshal(e.Inhalt)
	if err != nil {
		slog.Error("Live-Ereignis nicht lesbar", "art", e.Art, "error", err)
		return nil // die Verbindung bleibt, nur dieses Ereignis fällt aus
	}
	return s.roh(fmt.Sprintf("event: %s\ndata: %s\n\n", e.Art, inhalt))
}

func (s strom) roh(text string) error {
	if _, err := s.w.Write([]byte(text)); err != nil {
		return err
	}
	return s.leitung.Flush()
}
