// packen.go – Text geht gepackt (gzip) über die Leitung, wenn es sich lohnt.
//
// Ein Packer belegt mehr als ein Megabyte. Einer je Anfrage war fast der ganze Speicher des Servers,
// sobald viele zugleich etwas luden (28.12.2026, bei 500 Personen 980 von 1024 MB). Deshalb gibt es genau
// vier, die reihum gehen, und die Dateien der Oberfläche liegen schon gepackt bereit.
package main

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"strings"
)

// lohntAb: Was kleiner ist, passt ohnehin in ein Paket.
const lohntAb = 1400

// packer: Wer packen will, nimmt sich einen und legt ihn zurück. Sind alle vergeben, wartet er kurz.
var packer = vorrat(4)

func vorrat(anzahl int) chan *gzip.Writer {
	alle := make(chan *gzip.Writer, anzahl)
	for range anzahl {
		p, _ := gzip.NewWriterLevel(io.Discard, 5) // die Stufe gibt es, also kein Fehler
		alle <- p
	}
	return alle
}

func gepackt(inhalt []byte) []byte {
	p := <-packer
	defer func() { packer <- p }()
	return packeMit(p, inhalt)
}

func packeMit(p *gzip.Writer, inhalt []byte) []byte {
	var fertig bytes.Buffer
	p.Reset(&fertig)
	_, _ = p.Write(inhalt) // in den Speicher, das scheitert nicht
	_ = p.Close()
	return fertig.Bytes()
}

func nimmtGepackt(r *http.Request) bool {
	return strings.Contains(r.Header.Get("Accept-Encoding"), "gzip")
}

// packen packt die Antworten der Schnittstelle (JSON). Alles andere geht sofort durch: die
// Live-Verbindung, Anhänge und die Oberfläche.
func packen(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !nimmtGepackt(r) {
			next.ServeHTTP(w, r)
			return
		}
		s := &sammler{ResponseWriter: w}
		next.ServeHTTP(s, r)
		s.abschicken()
	})
}

// sammler hält eine Antwort in JSON zurück, bis sie vollständig ist.
type sammler struct {
	http.ResponseWriter
	inhalt bytes.Buffer
	status int // null, solange nichts entschieden ist
	haelt  bool
}

// Unwrap: http.ResponseController findet so die Leitung darunter.
func (s *sammler) Unwrap() http.ResponseWriter { return s.ResponseWriter }

func (s *sammler) WriteHeader(status int) {
	if s.status != 0 {
		return
	}
	s.status = status
	kopf := s.Header()
	// Steht die Länge oder das Packen schon fest, ist es eine Datei der Oberfläche.
	fertig := kopf.Get("Content-Length") != "" || kopf.Get("Content-Encoding") != ""
	s.haelt = !fertig && strings.HasPrefix(kopf.Get("Content-Type"), "application/json")
	if !s.haelt {
		s.ResponseWriter.WriteHeader(status)
	}
}

func (s *sammler) Write(b []byte) (int, error) {
	s.WriteHeader(http.StatusOK)
	if s.haelt {
		return s.inhalt.Write(b)
	}
	return s.ResponseWriter.Write(b)
}

// FlushError: Die Live-Verbindung schickt jede Meldung sofort hinaus.
func (s *sammler) FlushError() error {
	s.WriteHeader(http.StatusOK)
	if s.haelt {
		return nil
	}
	return http.NewResponseController(s.ResponseWriter).Flush()
}

func (s *sammler) abschicken() {
	if !s.haelt {
		return
	}
	inhalt := s.inhalt.Bytes()
	s.Header().Add("Vary", "Accept-Encoding")
	if len(inhalt) >= lohntAb {
		inhalt = gepackt(inhalt)
		s.Header().Set("Content-Encoding", "gzip")
	}
	s.ResponseWriter.WriteHeader(s.status)
	_, _ = s.ResponseWriter.Write(inhalt) // hört niemand mehr zu, ist nichts zu tun
}
