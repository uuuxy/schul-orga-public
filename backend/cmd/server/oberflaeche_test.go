package main

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

const testseite = `<script src="/theme.js"></script><script>start()</script>`

// programm ist lang genug, dass sich das Packen lohnt.
var programm = strings.Repeat("programm();", 40)

func hole(t *testing.T, pfad string) (antwort *httptest.ResponseRecorder, inhalt string) {
	t.Helper()
	dateien := fstest.MapFS{}
	for name, text := range map[string]string{
		"index.html": testseite, "theme.js": "design()", "_app/immutable/chunks/a1.js": programm,
		"_app/immutable/assets/b2.css": programm, "_app/immutable/assets/c3.woff2": "wOF2", "_app/version.json": programm,
	} {
		dateien[name] = &fstest.MapFile{Data: []byte(text)}
	}
	liefern, err := oberflaeche(dateien)
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.URL.Path = pfad
	r.Header.Set("Accept-Encoding", "gzip")
	antwort = httptest.NewRecorder()
	packen(liefern).ServeHTTP(antwort, r)
	var lesen io.Reader = antwort.Body
	if antwort.Header().Get("Content-Encoding") == "gzip" {
		if lesen, err = gzip.NewReader(antwort.Body); err != nil {
			t.Fatal(err)
		}
	}
	text, err := io.ReadAll(lesen)
	if err != nil {
		t.Fatal(err)
	}
	return antwort, string(text)
}

func TestOberflaecheDateien(t *testing.T) {
	const fuerImmer = "public, max-age=31536000, immutable"
	for pfad, soll := range map[string]struct{ inhalt, art, gepackt, haltbarkeit string }{
		"/_app/immutable/chunks/a1.js":    {programm, "text/javascript", "gzip", fuerImmer},
		"/_app/immutable/assets/b2.css":   {programm, "text/css", "gzip", fuerImmer},
		"/_app/immutable/assets/c3.woff2": {"wOF2", "font/woff2", "", fuerImmer}, // ist schon gepackt
		"/_app/version.json":              {programm, "application/json", "gzip", "no-cache"},
		"/theme.js":                       {"design()", "text/javascript", "", "no-cache"}, // zu klein
	} {
		w, inhalt := hole(t, pfad)
		kopf := w.Header()
		if w.Code != http.StatusOK || inhalt != soll.inhalt || !strings.HasPrefix(kopf.Get("Content-Type"), soll.art) ||
			kopf.Get("Content-Encoding") != soll.gepackt || kopf.Get("Cache-Control") != soll.haltbarkeit {
			t.Errorf("%s: %d, %q, %v", pfad, w.Code, inhalt, kopf)
		}
	}
}

// Was keine Datei ist, ist eine Seite der Oberfläche: auch ein Ordner, dessen Inhalt niemand sehen soll,
// und jeder Versuch, den Ordner zu verlassen. Ihr Skript startet, weil die Regeln seinen Inhalt nennen.
func TestOberflaecheSeiten(t *testing.T) {
	for _, pfad := range []string{"/", "/index.html", "/meine-antraege", "/dashboard/planung", "/../../etc/passwd", "/_app"} {
		w, inhalt := hole(t, pfad)
		if w.Code != http.StatusOK || inhalt != testseite || w.Header().Get("Cache-Control") != "no-cache" {
			t.Errorf("%s: %d, %q, %v", pfad, w.Code, inhalt, w.Header())
		}
		// printf 'start()' | openssl dgst -sha256 -binary | base64
		if regeln := w.Header().Get("Content-Security-Policy"); !strings.Contains(regeln, "script-src 'self' 'sha256-DIm7WJS6ZKDYe5qFLPy+h4JFI9Bol5QmYC57mt3Fb00=';") {
			t.Errorf("%s: %s", pfad, regeln)
		}
	}
	for _, pfad := range []string{"/_app/immutable/chunks/alt.js", "/_app/immutable/chunks/"} {
		if w, _ := hole(t, pfad); w.Code != http.StatusNotFound {
			t.Errorf("%s: %d statt 404", pfad, w.Code)
		}
	}
}
