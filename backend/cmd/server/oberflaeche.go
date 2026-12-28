// oberflaeche.go – liefert die Oberfläche aus (frontend/dist): ihre Dateien, und für jede Adresse ohne
// Datei die Startseite, denn welche Seiten es gibt, weiß nur die Oberfläche selbst.
package main

import (
	"bytes"
	"compress/gzip"
	"io/fs"
	"log/slog"
	"mime"
	"net/http"
	"os"
	"path"
	"regexp"
	"strings"
	"time"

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

	dateien, err := vorbereiten(ordner)
	if err != nil {
		return nil, err
	}
	start := datei{typ: "text/html; charset=utf-8", inhalt: startseite, gepackt: klein(startseite)}

	return func(w http.ResponseWriter, r *http.Request) {
		eine, da := dateien[r.URL.Path]
		switch {
		case da:
			w.Header().Set("Cache-Control", haltbarkeit(r.URL.Path))
			eine.liefern(w, r)
		case strings.HasPrefix(r.URL.Path, "/_app/"):
			// Ein Fenster von vor dem Update fragt nach Programmdateien, die es nicht mehr gibt.
			http.NotFound(w, r)
		default:
			w.Header().Set("Content-Security-Policy", regeln)
			w.Header().Set("Cache-Control", "no-cache")
			start.liefern(w, r)
		}
	}, nil
}

// datei der Oberfläche, im Speicher: Alle zusammen sind keine zwei Megabyte.
type datei struct {
	typ     string
	stand   time.Time
	inhalt  []byte
	gepackt []byte // nil, wo es nichts bringt: Schriften und Bilder sind schon klein
}

// vorbereiten liest jede Datei einmal, unter der Adresse, unter der es sie gibt.
func vorbereiten(ordner fs.FS) (map[string]datei, error) {
	dateien := map[string]datei{}
	err := fs.WalkDir(ordner, ".", func(pfad string, eintrag fs.DirEntry, err error) error {
		if err != nil || eintrag.IsDir() || pfad == "index.html" {
			return err
		}
		inhalt, err := fs.ReadFile(ordner, pfad)
		if err != nil {
			return err
		}
		eine := datei{typ: mime.TypeByExtension(path.Ext(pfad)), inhalt: inhalt, gepackt: klein(inhalt)}
		if eine.typ == "" {
			eine.typ = http.DetectContentType(inhalt)
		}
		if info, err := eintrag.Info(); err == nil {
			eine.stand = info.ModTime()
		}
		dateien["/"+pfad] = eine
		return nil
	})
	return dateien, err
}

// klein packt, so gut es geht: Es geschieht nur einmal, beim Start.
func klein(inhalt []byte) []byte {
	p, _ := gzip.NewWriterLevel(nil, gzip.BestCompression)
	if fertig := packeMit(p, inhalt); len(fertig) < len(inhalt)*9/10 {
		return fertig
	}
	return nil
}

func (d datei) liefern(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", d.typ)
	inhalt := d.inhalt
	if d.gepackt != nil {
		w.Header().Add("Vary", "Accept-Encoding")
		if nimmtGepackt(r) {
			w.Header().Set("Content-Encoding", "gzip")
			inhalt = d.gepackt
		}
	}
	http.ServeContent(w, r, "", d.stand, bytes.NewReader(inhalt))
}

// haltbarkeit: Unter /_app/immutable ändert sich mit dem Inhalt auch der Name, solche Dateien behält der
// Browser. Bei allen anderen fragt er nach, ob es eine neue gibt.
func haltbarkeit(pfad string) string {
	if strings.HasPrefix(pfad, "/_app/immutable/") {
		return "public, max-age=31536000, immutable"
	}
	return "no-cache"
}
