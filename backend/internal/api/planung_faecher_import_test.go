package api

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"

	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/store"
)

func TestGetSubjectFromAbbreviation_NormalizesToCanonicalID(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{in: "M", want: "M"},
		{in: "Mathematik", want: "M"},
		{in: "ETH", want: "ETHI"},
		{in: "INF", want: "INFO"},
		{in: "EK", want: "GEO"},
		{in: "  powi ", want: "POWI"},
		{in: "unknown", want: ""},
		// Neue Aliase
		{in: "KR", want: "RKA"},
		{in: "ER", want: "REV"},
		{in: "KATH", want: "RKA"},
		{in: "BI", want: "BIO"},
		{in: "PHY", want: "PH"},
		{in: "GE", want: "G"},
		{in: "GES", want: "G"},
		{in: "PW", want: "POWI"},
		{in: "IF", want: "INFO"},
		{in: "FRZ", want: "F"},
		{in: "WUK", want: "WU"},
	}

	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			if got := GetSubjectFromAbbreviation(tt.in); got != tt.want {
				t.Fatalf("GetSubjectFromAbbreviation(%q)=%q want %q", tt.in, got, tt.want)
			}
		})
	}
}

// Gelesen wird, was in den Spalten „Kürzel“ und „Fächer“ steht, auch unter einer Überschrift; ein
// Fach zählt unter seiner Kennung oder einer üblichen Schreibweise, wenn die Planung es kennt.
func TestFachzuordnungen(t *testing.T) {
	faecher := []domain.Subject{{ID: "M"}, {ID: "BIO"}, {ID: "RKA"}, {ID: "LBÄB"}}
	liste, unbekannt := fachzuordnungen([][]string{
		{"Kollegium 26/27"}, {"Name", "Fächer", "Kürzel"},
		{"Falke", "M, kr", "fal"}, {"Agnes", "BIO, ???, LBAB", "agn"}, {"ohne Kürzel", "M", ""}, {"zu kurz"}, {"Musik", "MU", "mus"},
	}, faecher)
	soll := []domain.Fachzuordnung{{Kuerzel: "FAL", FachID: "M"}, {Kuerzel: "FAL", FachID: "RKA"}, {Kuerzel: "AGN", FachID: "BIO"}, {Kuerzel: "AGN", FachID: "LBÄB"}}
	if !reflect.DeepEqual(liste, soll) || !reflect.DeepEqual(unbekannt, []string{"???", "MU"}) {
		t.Errorf("gelesen %v, unbekannt %v", liste, unbekannt)
	}
	if liste, _ := fachzuordnungen([][]string{{"fal", "M"}}, faecher); len(liste) != 1 {
		t.Errorf("ohne Überschrift gelten die ersten beiden Spalten: %v", liste)
	}
	if liste, unbekannt := fachzuordnungen(nil, faecher); len(liste) != 0 || len(unbekannt) != 0 {
		t.Error("eine leere Tabelle nennt niemanden")
	}
}

// hochladen schickt eine Datei im Feld „file“.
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

func TestImportFaecher(t *testing.T) {
	m := &store.MockStore{}
	m.GetAllSubjectsFunc = alleFaecher("M", "D")
	h := &Handler{store: m}
	mappe := excelize.NewFile()
	for zelle, wert := range map[string]string{"A1": "Kürzel", "B1": "Fächer", "A2": "fla", "B2": "M, D, XY", "A3": "pfl", "B3": "D"} {
		if err := mappe.SetCellValue("Sheet1", zelle, wert); err != nil {
			t.Fatal(err)
		}
	}
	inhalt, err := mappe.WriteToBuffer()
	if err != nil {
		t.Fatal(err)
	}
	got := erwarte[faecherImportAntwort](t, ausfuehren(h.HandleImportFaecher, hochladen(t, "faecher.xlsx", inhalt.Bytes())), http.StatusOK)
	if got.Lehrkraefte != 2 || got.Zuordnungen != 3 || strings.Join(got.Unbekannt, " ") != "XY" || strings.Join(got.Neu, " ") != "NEU" || len(m.Importiert) != 3 {
		t.Errorf("%+v, gespeichert %v", got, m.Importiert)
	}
	if text := fehlertext(t, ausfuehren(h.HandleImportFaecher, hochladen(t, "faecher.csv", []byte("fla;M"))), http.StatusBadRequest); !strings.Contains(text, ".xlsx") {
		t.Errorf("keine Excel-Datei: %q", text)
	}
	fehlertext(t, ausfuehren(h.HandleImportFaecher, httptest.NewRequest(http.MethodPost, "/x", nil)), http.StatusBadRequest)
}
