package uploads

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"schul-orga/backend/internal/domain"

	"github.com/go-chi/chi/v5"
)

// Ein Anhang geht nur an, wer den Antrag sieht: Ausliefern kennt nur die Anhänge, die es bekommt.
// Selbst ein falscher Pfad in der Datenbank führt nicht aus dem Upload-Verzeichnis hinaus.
func TestAusliefern(t *testing.T) {
	base := t.TempDir()
	uploadDir := filepath.Join(base, "uploads")
	if err := os.MkdirAll(uploadDir, 0o755); err != nil {
		t.Fatal(err)
	}
	geheim := filepath.Join(base, "secret.txt")
	for pfad, inhalt := range map[string]string{geheim: "TOP-SECRET", filepath.Join(uploadDir, "a1"): "hallo", filepath.Join(uploadDir, "a2"): "PK"} {
		if err := os.WriteFile(pfad, []byte(inhalt), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(geheim, filepath.Join(uploadDir, "verweis")); err != nil {
		t.Fatal(err)
	}
	anhaenge := []domain.Attachment{
		{ID: 1, Path: "a1", Filename: "Übersicht.html", FileType: "text/plain; charset=utf-8"},
		{ID: 2, Path: "a2", Filename: "Liste.xlsx", FileType: "application/zip"},
		{ID: 3, Path: "../secret.txt", Filename: "x.txt", FileType: "text/plain"},
		{ID: 4, Path: "verweis", Filename: "x.txt", FileType: "text/plain"},
	}
	h := pruefling(uploadDir, nil)
	r := chi.NewRouter()
	r.Get("/anhaenge/{anhang}", func(w http.ResponseWriter, req *http.Request) { h.Ausliefern(w, req, anhaenge) })

	faelle := []struct {
		name, pfad   string
		status       int
		typ, zeigen  string
		inhaltBeginn string
	}{
		{"Text zeigt der Browser als Text, auch wenn die Datei .html heißt", "/anhaenge/1", 200, "text/plain; charset=utf-8", "inline; filename*=utf-8''%C3%9Cbersicht.html", "hallo"},
		{"Office lädt er unter dem ursprünglichen Namen herunter", "/anhaenge/2", 200, "application/zip", "attachment; filename=Liste.xlsx", "PK"},
		{"Pfad nach oben", "/anhaenge/3", 404, "", "", ""},
		{"Verweis nach außen", "/anhaenge/4", 404, "", "", ""},
		{"Anhang eines anderen Antrags", "/anhaenge/5", 404, "", "", ""},
		{"keine Nummer", "/anhaenge/x", 404, "", "", ""},
	}
	for _, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, f.pfad, nil))
			if w.Code != f.status || strings.Contains(w.Body.String(), "TOP-SECRET") {
				t.Fatalf("Status %d, erwartet %d: %s", w.Code, f.status, w.Body)
			}
			if f.status != http.StatusOK {
				return
			}
			k := w.Header()
			if k.Get("Content-Type") != f.typ || k.Get("Content-Disposition") != f.zeigen || k.Get("X-Content-Type-Options") != "nosniff" {
				t.Errorf("Kopf: %q, %q", k.Get("Content-Type"), k.Get("Content-Disposition"))
			}
			if !strings.HasPrefix(w.Body.String(), f.inhaltBeginn) {
				t.Errorf("Inhalt %q", w.Body)
			}
		})
	}
}
