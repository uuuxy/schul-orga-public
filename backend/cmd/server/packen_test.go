package main

import (
	"bufio"
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"

	"schul-orga/backend/internal/api/common"
)

// frage schickt die Anfrage selbst, damit Go die Antwort nicht heimlich auspackt.
func frage(t *testing.T, server, annehmen string) (*http.Response, string) {
	t.Helper()
	r, err := http.NewRequest(http.MethodGet, server, nil)
	if err != nil {
		t.Fatal(err)
	}
	r.Header.Set("Accept-Encoding", annehmen)
	antwort, err := http.DefaultClient.Do(r)
	if err != nil {
		t.Fatal(err)
	}
	defer antwort.Body.Close()
	var lesen io.Reader = antwort.Body
	if antwort.Header.Get("Content-Encoding") == "gzip" {
		if lesen, err = gzip.NewReader(antwort.Body); err != nil {
			t.Fatal(err)
		}
	}
	inhalt, err := io.ReadAll(lesen)
	if err != nil {
		t.Fatal(err)
	}
	return antwort, string(inhalt)
}

func TestPackenNurWennEsSichLohnt(t *testing.T) {
	lang := strings.Repeat("Exkursion ", 300)
	for name, f := range map[string]struct{ text, annehmen, gepackt string }{
		"lang":                  {lang, "gzip, br", "gzip"},
		"kurz":                  {"Exkursion", "gzip, br", ""},
		"Browser kann es nicht": {lang, "identity", ""},
		"leer":                  {"", "gzip", ""},
	} {
		server := httptest.NewServer(packen(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			common.RespondJSON(w, http.StatusConflict, f.text)
		})))
		antwort, inhalt := frage(t, server.URL, f.annehmen)
		server.Close()
		if antwort.StatusCode != http.StatusConflict || inhalt != strconv.Quote(f.text)+"\n" || antwort.Header.Get("Content-Encoding") != f.gepackt {
			t.Errorf("%s: %d, %d Zeichen, %v", name, antwort.StatusCode, len(inhalt), antwort.Header)
		}
	}
}

// Die Live-Verbindung bleibt offen. Ihre Meldungen kommen trotzdem sofort an.
func TestPackenHaeltDieLiveVerbindungNichtAuf(t *testing.T) {
	gelesen := make(chan struct{})
	server := httptest.NewServer(packen(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "data: neu\n")
		if err := http.NewResponseController(w).Flush(); err != nil {
			t.Error(err)
		}
		<-gelesen
	})))
	defer server.Close()
	antwort, err := http.Get(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer antwort.Body.Close()
	if zeile, err := bufio.NewReader(antwort.Body).ReadString('\n'); zeile != "data: neu\n" || err != nil {
		t.Errorf("%q, %v", zeile, err)
	}
	close(gelesen)
}

// Viele zugleich teilen sich vier Packer. Keiner geht verloren, und niemand bekommt die Antwort eines anderen.
func TestPackenVieleZugleich(t *testing.T) {
	server := httptest.NewServer(packen(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		common.RespondJSON(w, http.StatusOK, strings.Repeat(r.URL.Path, 500))
	})))
	defer server.Close()
	var alle sync.WaitGroup
	for i := range 100 {
		alle.Go(func() {
			pfad := "/" + strconv.Itoa(i)
			if _, inhalt := frage(t, server.URL+pfad, "gzip"); inhalt != strconv.Quote(strings.Repeat(pfad, 500))+"\n" {
				t.Errorf("%s bekam %.20s", pfad, inhalt)
			}
		})
	}
	alle.Wait()
	if len(packer) != cap(packer) {
		t.Errorf("%d von %d Packern sind zurück", len(packer), cap(packer))
	}
}
