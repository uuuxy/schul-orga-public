// hintergrund.go – Arbeit neben den Anfragen: melden, Mails verschicken, aufräumen.
package util

import (
	"context"
	"log/slog"
	"runtime/debug"
	"time"
)

// pauseNachAbbruch, damit ein Fehler, der sofort wiederkommt, das Protokoll nicht flutet.
const pauseNachAbbruch = time.Minute

// ImHintergrund lässt arbeit laufen, bis sie von selbst endet. Bricht ein Programmfehler sie ab, steht
// er im Protokoll, und sie beginnt neu: Sonst ginge bis zum nächsten Neustart keine Mail mehr hinaus.
func ImHintergrund(ctx context.Context, name string, arbeit func(context.Context)) {
	go func() {
		for abgebrochen(ctx, name, arbeit) {
			select {
			case <-ctx.Done():
				return
			case <-time.After(pauseNachAbbruch):
			}
		}
	}()
}

func abgebrochen(ctx context.Context, name string, arbeit func(context.Context)) (ja bool) {
	defer func() {
		if grund := recover(); grund != nil {
			slog.Error("Hintergrundarbeit abgebrochen, beginnt gleich neu", "name", name, "error", grund, "stack", string(debug.Stack()))
			ja = true
		}
	}()
	arbeit(ctx)
	return false
}
