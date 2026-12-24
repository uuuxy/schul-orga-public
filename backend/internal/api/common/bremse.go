// bremse.go – Wie oft jemand in einem Zeitraum etwas darf: anmelden, einreichen, laden. Gezählt wird
// im Speicher, nach einem Neustart beginnt alles bei null.
package common

import (
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"sync"
	"time"

	"schul-orga/backend/internal/config"
)

// fenster zählt ab der ersten Anfrage, bis der Zeitraum um ist.
type fenster struct {
	anzahl int
	endet  time.Time
}

var (
	bremse      sync.Mutex
	gezaehlt    = map[string]fenster{}
	aufgeraeumt time.Time
)

// ZuViele zählt mit, wer was tut. Ist die Grenze überschritten, antwortet es selbst und liefert true.
func ZuViele(w http.ResponseWriter, was, wer string, grenze config.RateLimitConfig) bool {
	warten := zaehle(was+" "+wer, grenze, time.Now())
	if warten <= 0 {
		return false
	}
	sekunden := int(warten.Seconds()) + 1
	slog.Warn("Zu viele Anfragen", "was", was)
	w.Header().Set("Retry-After", strconv.Itoa(sekunden))
	RespondError(w, http.StatusTooManyRequests, "Zu viele Anfragen. Bitte warten Sie "+wartezeit(sekunden)+".")
	return true
}

// zaehle liefert, wie lange noch zu warten ist, sonst null.
func zaehle(schluessel string, grenze config.RateLimitConfig, jetzt time.Time) time.Duration {
	bremse.Lock()
	defer bremse.Unlock()
	if jetzt.Sub(aufgeraeumt) > time.Hour {
		for k, f := range gezaehlt {
			if !jetzt.Before(f.endet) {
				delete(gezaehlt, k)
			}
		}
		aufgeraeumt = jetzt
	}
	f := gezaehlt[schluessel]
	if !jetzt.Before(f.endet) {
		f = fenster{endet: jetzt.Add(grenze.Window)}
	}
	f.anzahl++
	gezaehlt[schluessel] = f
	if f.anzahl <= grenze.MaxRequests {
		return 0
	}
	return f.endet.Sub(jetzt)
}

// wartezeit als Text, ab zwei Minuten in Minuten.
func wartezeit(sekunden int) string {
	switch {
	case sekunden < 2:
		return "einen Moment"
	case sekunden < 120:
		return fmt.Sprintf("%d Sekunden", sekunden)
	default:
		return fmt.Sprintf("%d Minuten", (sekunden+59)/60)
	}
}
