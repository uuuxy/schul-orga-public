package kollegium

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/store"

	"github.com/go-chi/chi/v5"
	"github.com/xuri/excelize/v2"
)

func hochladen(t *testing.T, name string, inhalt []byte) *http.Request {
	t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	teil, err := form.CreateFormFile("file", name)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = teil.Write(inhalt)
	_ = form.Close()
	r := httptest.NewRequest(http.MethodPost, "/x", &body)
	r.Header.Set("Content-Type", form.FormDataContentType())
	return r
}

func antwort(t *testing.T, handler http.HandlerFunc, r *http.Request, status int) (inhalt map[string]any) {
	t.Helper()
	rr := httptest.NewRecorder()
	handler(rr, r)
	if rr.Code != status {
		t.Fatalf("Status %d, erwartet %d: %s", rr.Code, status, rr.Body)
	}
	_ = json.Unmarshal(rr.Body.Bytes(), &inhalt)
	return inhalt
}

func neu(lehrkraefte ...domain.Lehrkraft) (*Handler, *store.MockStore) {
	m := &store.MockStore{}
	m.Lehrkraefte = lehrkraefte
	return NewHandler(m), m
}

const vcard = "BEGIN:VCARD\r\nVERSION:3.0\r\nN:Weber;Anna;;;Web\r\nFN:Anna Weber\r\nEMAIL;TYPE=INTERNET;TYPE=HOME:alt@schule.test\r\nEMAIL;TYPE=INTERNET;TYPE=WORK:Weber@Schule.test\r\nEND:VCARD\r\n" +
	"BEGIN:VCARD\r\nN:Newsletter;;;;NEWS\r\nEMAIL:newsletter@schule.test\r\nEND:VCARD\r\n" +
	"BEGIN:VCARD\r\nN:Sekretariat;;;;\r\nEMAIL:buero@schule.test\r\nEND:VCARD\r\n"

func excel(t *testing.T) []byte {
	t.Helper()
	mappe := excelize.NewFile()
	for zelle, wert := range map[string]string{"A1": "Nachname", "B1": "E-Mail-Adresse", "C1": "Kürzel", "A2": "Weber", "B2": "weber@schule.test", "C2": "WEB"} {
		if err := mappe.SetCellValue("Sheet1", zelle, wert); err != nil {
			t.Fatal(err)
		}
	}
	inhalt, err := mappe.WriteToBuffer()
	if err != nil {
		t.Fatal(err)
	}
	return inhalt.Bytes()
}

// Jede der vier Dateiarten nennt dieselbe Lehrkraft; was ohne Adresse oder Kürzel dasteht, zählt als ausgelassen.
func TestVorschau_JedeDateiart(t *testing.T) {
	for name, f := range map[string]struct {
		inhalt      []byte
		ausgelassen float64
	}{
		"adressen.vcf":  {[]byte(vcard), 1},
		"liste.xlsx":    {excel(t), 0},
		"liste.csv":     {[]byte("\xef\xbb\xbfKürzel;E-Mail;Vorname\n web ;Weber@schule.test;Anna\n;buero@schule.test;\nABC;;Bea\n"), 2},
		"mit_komma.csv": {[]byte("Kuerzel,Email\nWEB,weber@schule.test\nWEB,weber@schule.test\n"), 0},
	} {
		t.Run(name, func(t *testing.T) {
			h, m := neu(domain.Lehrkraft{ID: 1, Email: "alt@schule.test", Kuerzel: "ALT"}, domain.Lehrkraft{ID: 2, Kuerzel: "OHNE"})
			got := antwort(t, h.Vorschau, hochladen(t, name, f.inhalt), http.StatusOK)
			neue, entfernt := got["neu"].([]any), got["entfernt"].([]any)
			if len(neue) != 1 || neue[0].(map[string]any)["kuerzel"] != "WEB" || neue[0].(map[string]any)["email"] != "weber@schule.test" {
				t.Errorf("neu: %v", neue)
			}
			if len(entfernt) != 1 || got["ausgelassen"] != f.ausgelassen {
				t.Errorf("entfernt %v, ausgelassen %v", entfernt, got["ausgelassen"])
			}
			if len(m.Lehrkraefte) != 2 {
				t.Error("die Vorschau ändert nichts")
			}
			antwort(t, h.Importieren, hochladen(t, name, f.inhalt), http.StatusOK)
			if len(m.Lehrkraefte) != 1 || m.Lehrkraefte[0].Kuerzel != "WEB" {
				t.Errorf("nach dem Import: %+v", m.Lehrkraefte)
			}
		})
	}
}

// Eine Datei, die nicht eindeutig ist, wird ganz abgelehnt, mit dem Grund.
func TestImportieren_LehntAb(t *testing.T) {
	for inhalt, grund := range map[string]string{
		"Kürzel;E-Mail\nHAU;a@schule.test\nHAU;b@schule.test\n": "Das Kürzel HAU steht zweimal in der Datei: a@schule.test und b@schule.test.",
		"Kürzel;E-Mail\nHAU;a@schule.test\nHAS;A@schule.test\n": "a@schule.test steht mit zwei Kürzeln in der Datei: HAU und HAS.",
		"Kürzel;E-Mail\nH U;a@schule.test\n":                    "H U (a@schule.test)",
		"Kürzel;E-Mail\n;a@schule.test\n":                       "keine Lehrkraft",
		"Name;Adresse\nHauser;a@schule.test\n":                  "fehlt die Spalte",
		"":                                                      "keine Tabelle",
	} {
		h, m := neu(domain.Lehrkraft{ID: 1, Email: "alt@schule.test", Kuerzel: "ALT"})
		for _, handler := range []http.HandlerFunc{h.Vorschau, h.Importieren} {
			if text, _ := antwort(t, handler, hochladen(t, "liste.csv", []byte(inhalt)), http.StatusBadRequest)["error"].(string); !strings.Contains(text, grund) {
				t.Errorf("%q: %q, erwartet %q", inhalt, text, grund)
			}
		}
		if len(m.Lehrkraefte) != 1 {
			t.Errorf("%q hat das Kollegium geändert", inhalt)
		}
	}
	h, m := neu()
	antwort(t, h.Importieren, httptest.NewRequest(http.MethodPost, "/x", nil), http.StatusBadRequest)
	antwort(t, h.Importieren, hochladen(t, "kaputt.xlsx", []byte("kein Excel")), http.StatusBadRequest)
	m.Fehler = errors.New("Datenbank weg")
	antwort(t, h.Importieren, hochladen(t, "liste.xlsx", excel(t)), http.StatusInternalServerError)
	antwort(t, h.Vorschau, hochladen(t, "liste.xlsx", excel(t)), http.StatusInternalServerError)
	antwort(t, h.Liste, httptest.NewRequest(http.MethodGet, "/x", nil), http.StatusInternalServerError)
}

func TestSpeichern(t *testing.T) {
	h, m := neu()
	senden := func(body string, status int) string {
		text, _ := antwort(t, h.Speichern, httptest.NewRequest(http.MethodPost, "/x", strings.NewReader(body)), status)["error"].(string)
		return text
	}
	senden(`{"email":" Weber@Schule.test ","kuerzel":"web"}`, http.StatusOK)
	if len(m.Lehrkraefte) != 1 || m.Lehrkraefte[0] != (domain.Lehrkraft{Email: "weber@schule.test", Kuerzel: "WEB"}) {
		t.Errorf("gespeichert: %+v", m.Lehrkraefte)
	}
	senden(`{"email":"weber","kuerzel":"WEB"}`, http.StatusBadRequest)
	senden(`{"email":"weber@schule.test","kuerzel":""}`, http.StatusBadRequest)
	senden(`kein JSON`, http.StatusBadRequest)
	m.Fehler = domain.ErrAdresseVergeben
	senden(`{"id":7,"email":"werner@schule.test","kuerzel":"WEB"}`, http.StatusConflict)
	m.Fehler = sql.ErrNoRows
	senden(`{"id":7,"email":"werner@schule.test","kuerzel":"WEB"}`, http.StatusNotFound)
	m.Fehler = domain.ErrDuplicate
	if text := senden(`{"email":"werner@schule.test","kuerzel":"WEB"}`, http.StatusConflict); text != "Das Kürzel WEB hat schon eine andere Lehrkraft." {
		t.Errorf("doppelt: %q", text)
	}
}

func TestEntfernen(t *testing.T) {
	h, m := neu(domain.Lehrkraft{ID: 3, Email: "weber@schule.test", Kuerzel: "WEB"})
	for _, f := range []struct {
		id     string
		status int
	}{{"x", http.StatusNotFound}, {"4", http.StatusNotFound}, {"3", http.StatusOK}, {"3", http.StatusNotFound}} {
		pfad := chi.NewRouteContext()
		pfad.URLParams.Add("id", f.id)
		r := httptest.NewRequest(http.MethodDelete, "/x", nil)
		antwort(t, h.Entfernen, r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, pfad)), f.status)
	}
	if len(m.Lehrkraefte) != 0 {
		t.Errorf("noch da: %+v", m.Lehrkraefte)
	}
}
