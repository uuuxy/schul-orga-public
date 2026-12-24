// logger.go – das Protokoll des Servers: strukturiert, in Produktion als JSON, ohne Adressen.
package util

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/natefinch/lumberjack.v2"
)

var adressmuster = regexp.MustCompile(`([\p{L}\p{N}])[\p{L}\p{N}._%+-]*@([\p{L}\p{N}.-]+)`)

// MaskiereAdressen kürzt jede E-Mail-Adresse im Text: „anna.weber@schule.test“ wird „a***@schule.test“.
func MaskiereAdressen(text string) string { return adressmuster.ReplaceAllString(text, "$1***@$2") }

// ohneAdressen hält Adressen aus dem Protokoll, auch solche in Fehlertexten des Mailservers. So muss
// keine Stelle im Code daran denken.
func ohneAdressen(_ []string, a slog.Attr) slog.Attr {
	switch wert := a.Value.Any().(type) {
	case string:
		a.Value = slog.StringValue(MaskiereAdressen(wert))
	case error:
		a.Value = slog.StringValue(MaskiereAdressen(wert.Error()))
	case []string:
		a.Value = slog.StringValue(MaskiereAdressen(strings.Join(wert, ", ")))
	}
	return a
}

// ohneAbbrueche lässt weg, was nur scheiterte, weil der Browser die Anfrage beendet hat: Jemand hat die
// Seite gewechselt, bevor sie geladen war. Neben echten Fehlern stünde das hundertmal am Tag.
type ohneAbbrueche struct{ slog.Handler }

func (h ohneAbbrueche) Handle(ctx context.Context, eintrag slog.Record) error {
	abgebrochen := false
	eintrag.Attrs(func(a slog.Attr) bool {
		if err, ok := a.Value.Any().(error); ok {
			abgebrochen = errors.Is(err, context.Canceled) || strings.Contains(err.Error(), "canceling statement due to user request")
		}
		return !abgebrochen
	})
	if abgebrochen {
		return nil
	}
	return h.Handler.Handle(ctx, eintrag)
}

// InitLogger richtet das Protokoll ein. Mit datei geht es zusätzlich dorthin, höchstens vier Wochen
// zurück.
func InitLogger(env, datei string) {
	var ziel io.Writer = os.Stdout
	if datei != "" {
		if err := os.MkdirAll(filepath.Dir(datei), 0o750); err != nil {
			slog.Error("Der Ordner für das Protokoll lässt sich nicht anlegen", "error", err)
		} else {
			ziel = io.MultiWriter(os.Stdout, &lumberjack.Logger{Filename: datei, MaxSize: 10, MaxBackups: 3, MaxAge: 28, Compress: true})
		}
	}
	optionen := &slog.HandlerOptions{Level: slog.LevelInfo, ReplaceAttr: ohneAdressen}
	var handler slog.Handler = slog.NewTextHandler(ziel, optionen)
	if IsProduction(env) {
		handler = slog.NewJSONHandler(ziel, optionen)
	}
	slog.SetDefault(slog.New(ohneAbbrueche{handler}))
}
