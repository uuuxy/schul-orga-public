package uploads

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"io/fs"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"schul-orga/backend/internal/config"
	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/store"
	"schul-orga/backend/internal/util"
)

func pruefling(uploadDir string, repo store.TaskWriter) *Handler {
	cfg := &config.Config{}
	cfg.Paths.UploadDir = uploadDir
	return NewHandler(repo, cfg)
}

// formular packt eine Datei ein, wie der Browser sie schickt.
func formular(t *testing.T, name string, inhalt []byte) (*bytes.Buffer, string) {
	t.Helper()
	koerper := &bytes.Buffer{}
	mw := multipart.NewWriter(koerper)
	teil, err := mw.CreateFormFile("file", name)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = teil.Write(inhalt)
	_ = mw.Close()
	return koerper, mw.FormDataContentType()
}

var png = append([]byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}, make([]byte, 64)...)

// Was eine Datei ist, entscheidet ihr Inhalt; gespeichert wird sie unter einem zufälligen Namen.
func TestUploadAttachment(t *testing.T) {
	for _, f := range []struct {
		name, datei string
		inhalt      []byte
		meldung     string
	}{
		{"Bild", "Attest Müller.png", png, ""},
		{"Text, trotz charset im erkannten Typ", "notiz.txt", []byte("Hallo, Text."), ""},
		{"docx ist ein ZIP-Archiv", "plan.docx", append([]byte("PK\x03\x04"), make([]byte, 64)...), ""},
		{"Programm, als Bild getarnt", "harmlos.png", append([]byte("MZ"), make([]byte, 64)...), "Diese Datei geht nicht."},
		{"genau 10 MB", "gross.png", append(png, make([]byte, hoechstensBytes-len(png))...), ""},
		{"mehr als 10 MB", "riesig.png", append(png, make([]byte, hoechstensBytes+umschlagBytes)...), "zu groß, höchstens 10 MB"},
	} {
		t.Run(f.name, func(t *testing.T) {
			var gespeichert domain.Attachment
			repo := &store.MockStore{AnhangMock: store.AnhangMock{CreateAttachmentFunc: func(_ context.Context, a domain.Attachment) (int, error) {
				gespeichert = a
				return 7, nil
			}}}
			ordner := t.TempDir()
			koerper, typ := formular(t, f.datei, f.inhalt)
			r := httptest.NewRequest(http.MethodPost, "/", koerper)
			r.Header.Set("Content-Type", typ)
			w := httptest.NewRecorder()
			pruefling(ordner, repo).UploadAttachment(w, r)

			if f.meldung != "" {
				if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), f.meldung) || gespeichert.Path != "" {
					t.Fatalf("%d %s, gespeichert %+v", w.Code, w.Body, gespeichert)
				}
				return
			}
			var antwort domain.Attachment
			if err := json.Unmarshal(w.Body.Bytes(), &antwort); err != nil || w.Code != http.StatusCreated || antwort.ID != 7 {
				t.Fatalf("%d %s", w.Code, w.Body)
			}
			inhalt, err := os.ReadFile(filepath.Join(ordner, gespeichert.Path))
			if err != nil || !bytes.Equal(inhalt, f.inhalt) {
				t.Errorf("Datei %s: %v, %d Bytes", gespeichert.Path, err, len(inhalt))
			}
			if gespeichert.Filename != f.datei || strings.Contains(gespeichert.Path, strings.TrimSuffix(f.datei, filepath.Ext(f.datei))) {
				t.Errorf("eingetragen: %+v", gespeichert)
			}
		})
	}
}

// Die Datei geht nach und nach auf die Platte. Läge sie ganz im Speicher, reichte er nicht mehr, sobald
// siebzig Leute zugleich ein Foto von 10 MB schicken: Der Server startete dann neu (gemessen am 27.12.2026).
func TestUploadAttachment_LiegtNieGanzImSpeicher(t *testing.T) {
	repo := &store.MockStore{AnhangMock: store.AnhangMock{CreateAttachmentFunc: func(context.Context, domain.Attachment) (int, error) { return 7, nil }}}
	koerper, typ := formular(t, "gross.png", append(png, make([]byte, hoechstensBytes-len(png))...))
	r := httptest.NewRequest(http.MethodPost, "/", koerper)
	r.Header.Set("Content-Type", typ)
	w, h := httptest.NewRecorder(), pruefling(t.TempDir(), repo)
	var vorher, nachher runtime.MemStats
	runtime.ReadMemStats(&vorher)
	h.UploadAttachment(w, r)
	runtime.ReadMemStats(&nachher)
	if belegt := nachher.TotalAlloc - vorher.TotalAlloc; w.Code != http.StatusCreated || belegt > 1<<20 {
		t.Errorf("%d %s, für 10 MB %d KB belegt", w.Code, w.Body, belegt>>10)
	}
}

// Wer schon 50 Dateien ohne Antrag liegen hat, kann keine weitere ablegen: Ein einziges Konto füllte
// sonst die Platte.
func TestUploadAttachment_ZuVieleOhneAntrag(t *testing.T) {
	for wartende, code := range map[int]int{hoechstensWartende - 1: http.StatusCreated, hoechstensWartende: http.StatusTooManyRequests} {
		ordner := t.TempDir()
		koerper, typ := formular(t, "bild.png", png)
		r := httptest.NewRequest(http.MethodPost, "/", koerper)
		r.Header.Set("Content-Type", typ)
		w := httptest.NewRecorder()
		pruefling(ordner, &store.MockStore{AnhangMock: store.AnhangMock{Wartende: wartende}}).UploadAttachment(w, r)
		if liegt, _ := os.ReadDir(ordner); w.Code != code || (len(liegt) > 0) != (code == http.StatusCreated) {
			t.Errorf("%d warten: %d %s, im Ordner %v", wartende, w.Code, w.Body, liegt)
		}
	}
}

// Bricht die Verbindung ab, bleibt keine halbe Datei liegen.
func TestUploadAttachment_Abgebrochen(t *testing.T) {
	repo := &store.MockStore{AnhangMock: store.AnhangMock{CreateAttachmentFunc: func(context.Context, domain.Attachment) (int, error) {
		t.Error("eingetragen")
		return 7, nil
	}}}
	ganz, typ := formular(t, "bild.png", append(png, make([]byte, 5000)...))
	for _, bis := range []int{20, 300, 4000} {
		ordner := t.TempDir()
		r := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(ganz.Bytes()[:bis]))
		r.Header.Set("Content-Type", typ)
		w := httptest.NewRecorder()
		pruefling(ordner, repo).UploadAttachment(w, r)
		if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "nicht vollständig") {
			t.Errorf("nach %d Bytes: %d %s", bis, w.Code, w.Body)
		}
		_ = filepath.WalkDir(ordner, func(pfad string, e fs.DirEntry, _ error) error {
			if !e.IsDir() {
				t.Errorf("nach %d Bytes liegt %s noch da", bis, pfad)
			}
			return nil
		})
	}
}

// Ein Anhang darf länger unterwegs sein als eine gewöhnliche Anfrage, auch durch alle Hüllen, die der
// Server um die Antwort legt. Vorher brach er ab und meldete „zu groß“.
func TestUploadAttachment_LangsameVerbindung(t *testing.T) {
	repo := &store.MockStore{AnhangMock: store.AnhangMock{CreateAttachmentFunc: func(context.Context, domain.Attachment) (int, error) { return 7, nil }}}
	h := http.HandlerFunc(pruefling(t.TempDir(), repo).UploadAttachment)
	server := httptest.NewUnstartedServer(util.SlogRequestLogger(false)(h))
	server.Config.ReadTimeout = 100 * time.Millisecond
	server.Start()
	defer server.Close()

	koerper, typ := formular(t, "bild.png", png)
	anfang, rest := koerper.Bytes()[:40], koerper.Bytes()[40:]
	lesen, schreiben := io.Pipe()
	go func() {
		_, _ = schreiben.Write(anfang)
		time.Sleep(300 * time.Millisecond)
		_, _ = schreiben.Write(rest)
		_ = schreiben.Close()
	}()
	antwort, err := http.Post(server.URL, typ, lesen)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = antwort.Body.Close() }()
	if antwort.StatusCode != http.StatusCreated {
		text, _ := io.ReadAll(antwort.Body)
		t.Fatalf("%d %s", antwort.StatusCode, text)
	}
}
