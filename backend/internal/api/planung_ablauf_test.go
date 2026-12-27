package api

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"schul-orga/backend/internal/config"
	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/store"
)

// planungsMock: zwei Klassen, zwei Fächer zu vier und zwei Stunden, FLA (9) hat Mathematik in
// der 5g1, in der 5g2 sogar zu zweit mit PFL (7).
func planungsMock() *store.MockStore {
	m := abfrageLaeuftMock()
	m.GetMatrixDataFunc = func(_ context.Context, jahr string) (*domain.MatrixData, error) {
		return &domain.MatrixData{
			Classes:         []domain.Class{{ID: 1, Name: "5g1", GradeLevel: 5}, {ID: 2, Name: "5g2", GradeLevel: 5}},
			Subjects:        []domain.Subject{{ID: "M", Name: "Mathematik"}, {ID: "E", Name: "Englisch"}},
			CurriculumHours: []domain.CurriculumHour{{Grade: 5, Branch: "G", SubjectID: "M", HoursPerWeek: 4}, {Grade: 5, Branch: "G", SubjectID: "E", HoursPerWeek: 2}},
		}, nil
	}
	m.GetZuteilungenFunc = func(context.Context, string) ([]domain.Zuteilung, error) {
		return []domain.Zuteilung{{ClassID: 2, SubjectID: "M", UserID: 9}, {ClassID: 2, SubjectID: "M", UserID: 7}, {ClassID: 1, SubjectID: "M", UserID: 9}}, nil
	}
	return m
}

func holen(handler http.HandlerFunc, pfad string) *httptest.ResponseRecorder {
	rr := httptest.NewRecorder()
	handler(rr, alsFLA(http.MethodGet, pfad, ""))
	return rr
}

// Zwei Lehrkräfte in einer Zelle füllen sie einmal: 8 von 12 Stunden, nicht 12.
func TestGetAblauf(t *testing.T) {
	m := planungsMock()
	am := time.Now()
	m.VeroeffentlichtAmFunc = func(context.Context, string) (*time.Time, error) { return &am, nil }
	m.GetPlanungslehrkraefteFunc = func(context.Context, string) ([]domain.Planungslehrkraft, error) {
		return make([]domain.Planungslehrkraft, 2), nil
	}
	m.GetKlassenFunc = func(_ context.Context, jahr string) ([]domain.Class, error) {
		if jahr != "27/28" {
			t.Errorf("gefragt ist das Folgejahr, kam %s", jahr)
		}
		return make([]domain.Class, 5), nil
	}
	rr := holen((&Handler{store: m}).HandleGetAblauf, "/x?year=26/27")
	var got ablaufAntwort
	if err := json.Unmarshal(rr.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.StundenBedarf != 12 || got.StundenVerteilt != 8 || got.Zuteilungen != 3 {
		t.Errorf("Stunden %d von %d, %d Zuteilungen; erwartet 8 von 12 aus 3", got.StundenVerteilt, got.StundenBedarf, got.Zuteilungen)
	}
	if got.Klassen != 2 || len(got.Lehrkraefte) != 2 || got.Folgejahr != "27/28" || got.FolgejahrKlassen != 5 || got.VeroeffentlichtAm == nil {
		t.Errorf("%+v", got)
	}
}

// Den Phasenstand sieht jede angemeldete Person: ohne Jahr gilt das der Planung, und Namen
// stehen keine darin.
func TestGetPhasenstand(t *testing.T) {
	m := &store.MockStore{}
	m.GetAbfrageFunc = func(_ context.Context, jahr string) (domain.Abfrage, error) {
		return domain.Abfrage{SchoolYear: jahr, Laeuft: true}, nil
	}
	m.GetVeroeffentlichtesJahrFunc = func(context.Context) (string, error) { return "25/26", nil }
	rr := holen((&Handler{store: m}).HandleGetPhasenstand, "/x?year=27/28")
	var got map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if soll := map[string]any{"school_year": "27/28", "laeuft": true, "frist": nil, "veroeffentlicht": "25/26"}; !reflect.DeepEqual(got, soll) {
		t.Fatalf("%v, erwartet %v", got, soll)
	}
}

func TestVeroeffentlichenUndZuruecknehmen(t *testing.T) {
	var schritte []string
	m := &store.MockStore{}
	m.VeroeffentlicheFunc = func(_ context.Context, jahr string) error { schritte = append(schritte, "+"+jahr); return nil }
	m.NimmZurueckFunc = func(_ context.Context, jahr string) error { schritte = append(schritte, "-"+jahr); return nil }
	h := &Handler{store: m, config: &config.Config{}}
	for _, handler := range []http.HandlerFunc{h.HandleVeroeffentlichen, h.HandleZuruecknehmen} {
		if rr := schicke(handler, `{"school_year":"26/27"}`); rr.Code != http.StatusOK {
			t.Fatalf("%d %s", rr.Code, rr.Body)
		}
	}
	if rr := schicke(h.HandleVeroeffentlichen, `{}`); rr.Code != http.StatusBadRequest {
		t.Fatalf("ohne Schuljahr: %d", rr.Code)
	}
	if strings.Join(schritte, " ") != "+26/27 -26/27" {
		t.Fatalf("Schritte %v", schritte)
	}
}

// Beim Veröffentlichen bekommt das Kollegium nur auf Wunsch eine Mail, dann mit dem Weg zum eigenen
// Unterricht.
func TestVeroeffentlichen_MailNurAufWunsch(t *testing.T) {
	p := neuerAbfragePruefstand()
	p.store.VeroeffentlicheFunc = func(context.Context, string) error { return nil }
	if rr := schicke(p.h.HandleVeroeffentlichen, `{"school_year":"26/27"}`); !strings.Contains(rr.Body.String(), `"gesendet":0`) || len(p.post) != 0 {
		t.Fatalf("%s, Post: %v", rr.Body, p.post)
	}
	rr := schicke(p.h.HandleVeroeffentlichen, `{"school_year":"26/27","mail":true}`)
	if !strings.Contains(rr.Body.String(), `"gesendet":2`) || p.post["pfl@schule.test"][0] != "Ihr Unterricht im Schuljahr 26/27" {
		t.Fatalf("%s, Post: %v", rr.Body, p.post)
	}
	// Gescheitert oder schon veröffentlicht, etwa aus einem zweiten Fenster: keine Mail.
	for grund, code := range map[error]int{errors.New("Datenbank weg"): http.StatusInternalServerError, domain.ErrInzwischenAnders: http.StatusConflict} {
		p.store.VeroeffentlicheFunc = func(context.Context, string) error { return grund }
		p.post = map[string][2]string{}
		if rr := schicke(p.h.HandleVeroeffentlichen, `{"school_year":"26/27","mail":true}`); rr.Code != code || len(p.post) != 0 {
			t.Errorf("%v: %d %s, Post: %v", grund, rr.Code, rr.Body, p.post)
		}
	}
}

// „Mein Unterricht“ zeigt nur die eigenen Zuteilungen, und vor der Veröffentlichung gar nichts.
func TestGetMeinUnterricht(t *testing.T) {
	m := planungsMock()
	veroeffentlicht := ""
	m.GetVeroeffentlichtesJahrFunc = func(context.Context) (string, error) { return veroeffentlicht, nil }
	deputat := 25.5
	m.GetMeineEinsatzwuenscheFunc = func(context.Context, int, string) (domain.Einsatzwuensche, error) {
		return domain.Einsatzwuensche{LehrkraftStunden: domain.LehrkraftStunden{Deputat: &deputat, Reduzierung: 1}}, nil
	}
	h := &Handler{store: m}

	if rr := holen(h.HandleGetMeinUnterricht, "/x"); strings.TrimSpace(rr.Body.String()) != `{"school_year":"","unterricht":[],"summe":0,"soll":null}` {
		t.Fatalf("vor der Veröffentlichung: %s", rr.Body)
	}
	veroeffentlicht = "26/27"
	rr := holen(h.HandleGetMeinUnterricht, "/x")
	if strings.TrimSpace(rr.Body.String()) != `{"school_year":"26/27","unterricht":[{"klasse":"5g1","fach":"Mathematik","stunden":4},{"klasse":"5g2","fach":"Mathematik","stunden":4}],"summe":8,"soll":24.5}` {
		t.Fatalf("danach: %s", rr.Body)
	}
	fehlertext(t, ausfuehren(h.HandleGetMeinUnterricht, asUser(alsFLA(http.MethodGet, "/x", ""), "buero@schule.test", domain.RoleTeacher)), http.StatusForbidden)
}

func TestExportEinsatzwuensche(t *testing.T) {
	m := planungsMock()
	am := time.Date(2026, 12, 1, 14, 5, 0, 0, time.Local)
	deputat := 25.5
	m.GetPlanungslehrkraefteFunc = func(context.Context, string) ([]domain.Planungslehrkraft, error) {
		return []domain.Planungslehrkraft{
			{Lehrkraft: fla, Einsatzwuensche: domain.Einsatzwuensche{AbgegebenAm: &am,
				LehrkraftStunden: domain.LehrkraftStunden{Deputat: &deputat}, Sonstiges: domain.Sonstiges{Hinweis: "=1+1; bitte \"früh\""}}},
			{Lehrkraft: domain.Lehrkraft{Kuerzel: "PFL"}}}, nil
	}
	m.GetWishesFunc = func(context.Context, string) ([]domain.Wish, error) {
		return []domain.Wish{{UserKuerzel: "FLA", ClassID: 2, SubjectID: "E", Priority: 1}, {UserKuerzel: "FLA", ClassID: 1, SubjectID: "M", Priority: 1}, {UserKuerzel: "FLA", ClassID: 1, SubjectID: "E", Priority: 3}}, nil
	}
	rr := holen((&Handler{store: m}).HandleExportEinsatzwuensche, "/x?year=26/27")
	if d := rr.Header().Get("Content-Disposition"); d != "attachment; filename=einsatzwuensche_26-27.csv" {
		t.Fatalf("Dateiname: %s", d)
	}
	leser := csv.NewReader(strings.NewReader(strings.TrimPrefix(rr.Body.String(), "\xef\xbb\xbf")))
	leser.Comma = ';'
	zeilen, err := leser.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	soll := [][]string{
		einsatzwuenscheSpalten,
		{"FLA", "fla@schule.test", "01.12.2026 14:05", "25,5", "0", "", "25,5", "5g1 Mathematik, 5g2 Englisch", "", "5g1 Englisch", "", "", "", "", "'=1+1; bitte \"früh\""},
		{"PFL", "", "", "", "", "", "", "", "", "", "", "", "", "", ""},
	}
	if !reflect.DeepEqual(zeilen, soll) {
		t.Fatalf("Zeilen:\n%q\nerwartet:\n%q", zeilen, soll)
	}
}
