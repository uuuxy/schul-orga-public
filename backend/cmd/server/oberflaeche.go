// oberflaeche.go – liefert die Oberfläche aus (frontend/dist): ihre Dateien, und für jede Adresse ohne
// Datei die Startseite, denn welche Seiten es gibt, weiß nur die Oberfläche selbst.
package main

import (
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"regexp"
	"strings"

	"schul-orga/backend/internal/api/auth"

	"github.com/go-chi/chi/v5"
)

// skriptInDerSeite ist das kleine Skript, mit dem SvelteKit die Oberfläche startet.
var skriptInDerSeite = regexp.MustCompile(`(?s)<script>(.*?)</script>`)

// setupFrontend hängt die Oberfläche an alle Adressen, die nicht zur Schnittstelle gehören.
func setupFrontend(r chi.Router, ordner string) {
	// Im Container steht der Ordner in STATIC_DIR, bei der Entwicklung liegt er im Repository.
	orte := []string{"frontend/dist", "../frontend/dist"}
	if ordner != "" {
		orte = []string{ordner}
	}
	for _, ort := range orte {
		if liefern, err := oberflaeche(os.DirFS(ort)); err == nil {
			slog.Info("Oberfläche gefunden", "ordner", ort)
			r.Get("/*", liefern)
			return
		}
	}
	slog.Warn("Keine Oberfläche gefunden, es antwortet nur die Schnittstelle", "gesucht", orte)
}

// oberflaeche liest einmal beim Start, was es gibt: Im Betrieb ändert sich der Ordner nicht, und was
// nicht auf der Liste steht, liefert der Server nicht aus.
func oberflaeche(ordner fs.FS) (http.HandlerFunc, error) {
	startseite, err := fs.ReadFile(ordner, "index.html")
	if err != nil {
		return nil, err
	}
	var skripte []string
	for _, treffer := range skriptInDerSeite.FindAllSubmatch(startseite, -1) {
		skripte = append(skripte, string(treffer[1]))
	}
	regeln := auth.Inhaltsregeln(skripte...)

	vorhanden := map[string]bool{}
	err = fs.WalkDir(ordner, ".", func(pfad string, eintrag fs.DirEntry, err error) error {
		vorhanden["/"+pfad] = err == nil && !eintrag.IsDir() && pfad != "index.html"
		return err
	})
	dateien := http.FileServerFS(ordner)

	return func(w http.ResponseWriter, r *http.Request) {
		switch {
		case vorhanden[r.URL.Path]:
			w.Header().Set("Cache-Control", haltbarkeit(r.URL.Path))
			dateien.ServeHTTP(w, r)
		case strings.HasPrefix(r.URL.Path, "/_app/"):
			// Ein Fenster von vor dem Update fragt nach Programmdateien, die es nicht mehr gibt.
			http.NotFound(w, r)
		default:
			w.Header().Set("Content-Security-Policy", regeln)
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Cache-Control", "no-cache")
			_, _ = w.Write(startseite)
		}
	}, err
}

// haltbarkeit: Unter /_app/immutable ändert sich mit dem Inhalt auch der Name, solche Dateien behält der
// Browser. Bei allen anderen fragt er nach, ob es eine neue gibt.
func haltbarkeit(pfad string) string {
	if strings.HasPrefix(pfad, "/_app/immutable/") {
		return "public, max-age=31536000, immutable"
	}
	return "no-cache"
}
