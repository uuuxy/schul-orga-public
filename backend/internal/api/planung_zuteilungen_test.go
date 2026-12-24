package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"schul-orga/backend/internal/api/live"
	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/store"
)

// cockpitUndLehrkraft: ein Hub mit je einem offenen Fenster der Schulleitung und einer Lehrkraft.
func cockpitUndLehrkraft(t *testing.T) (hub *live.Hub, cockpit, lehrkraft *live.Verbindung) {
	t.Helper()
	hub = live.NeuerHub()
	cockpit, _ = hub.Verbinden(domain.Person{Adresse: "sl@schule.test", Rolle: domain.RoleAdmin})
	lehrkraft, _ = hub.Verbinden(domain.Person{Adresse: "lk@schule.test", Rolle: "teacher"})
	return hub, cockpit, lehrkraft
}

// erwarteEreignis liest das nächste Ereignis eines Fensters; leer heißt: Es darf keines da sein.
func erwarteEreignis(t *testing.T, wer string, v *live.Verbindung, art string) any {
	t.Helper()
	select {
	case e := <-v.Ereignisse():
		if e.Art != art {
			t.Fatalf("%s bekam %q %v, erwartet %q", wer, e.Art, e.Inhalt, art)
		}
		return e.Inhalt
	default:
		if art != "" {
			t.Fatalf("%s bekam kein Ereignis, erwartet %q", wer, art)
		}
		return nil
	}
}

func TestHandlePostZuteilung_ByHandAndOnlyTheCockpitHearsOfIt(t *testing.T) {
	hub, cockpit, lehrkraft := cockpitUndLehrkraft(t)
	var gespeichert domain.Zuteilung
	mockStore := abfrageLaeuftMock()
	mockStore.SaveZuteilungFunc = func(ctx context.Context, z domain.Zuteilung) (domain.Zuteilung, error) {
		gespeichert = z
		z.ID, z.UserKuerzel = 5, "PFL"
		return z, nil
	}
	h := &Handler{live: hub, store: mockStore}

	body := `{"school_year":"26/27","class_id":3,"subject_id":"M","user_kuerzel":"PFL"}`
	rr := httptest.NewRecorder()
	h.HandlePostZuteilung(rr, httptest.NewRequest(http.MethodPost, "/api/planung/zuteilungen", strings.NewReader(body)))

	if rr.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rr.Code, rr.Body.String())
	}
	want := domain.Zuteilung{SchoolYear: "26/27", ClassID: 3, SubjectID: "M", UserID: 7, Herkunft: domain.HerkunftHand}
	if gespeichert != want {
		t.Fatalf("saved %+v, want %+v", gespeichert, want)
	}
	erwarteEreignis(t, "Cockpit", cockpit, live.Zuteilung)
	erwarteEreignis(t, "Lehrkraft", lehrkraft, "") // erst nach dem Veröffentlichen
}

func TestHandlePostZuteilung_RejectsIncompleteRequests(t *testing.T) {
	cases := map[string]string{
		"ohne Fach":          `{"class_id":3,"user_kuerzel":"PFL"}`,
		"ohne Lehrkraft":     `{"class_id":3,"subject_id":"M"}`,
		"unbekanntes Kürzel": `{"class_id":3,"subject_id":"M","user_kuerzel":"XXX"}`,
		"kein JSON":          `Klasse 3`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			mockStore := abfrageLaeuftMock()
			mockStore.SaveZuteilungFunc = func(ctx context.Context, z domain.Zuteilung) (domain.Zuteilung, error) {
				t.Fatal("an incomplete request must not be saved")
				return z, nil
			}
			rr := httptest.NewRecorder()
			(&Handler{store: mockStore}).HandlePostZuteilung(rr,
				httptest.NewRequest(http.MethodPost, "/api/planung/zuteilungen", strings.NewReader(body)))
			if rr.Code != http.StatusBadRequest {
				t.Fatalf("expected 400, got %d: %s", rr.Code, rr.Body.String())
			}
		})
	}
}

func TestHandleDeleteZuteilung(t *testing.T) {
	hub, cockpit, lehrkraft := cockpitUndLehrkraft(t)
	mockStore := &store.MockStore{}
	mockStore.DeleteZuteilungFunc = func(ctx context.Context, id int) (domain.Zuteilung, error) {
		if id != 5 {
			return domain.Zuteilung{}, store.ErrZuteilungFehlt
		}
		return domain.Zuteilung{ID: 5, ClassID: 3, SubjectID: "M"}, nil
	}
	h := &Handler{live: hub, store: mockStore}

	rr := httptest.NewRecorder()
	h.HandleDeleteZuteilung(rr, mitID(httptest.NewRequest(http.MethodDelete, "/api/planung/zuteilungen/9", nil), "9"))
	if rr.Code != http.StatusNotFound {
		t.Fatalf("a missing assignment must answer 404, got %d", rr.Code)
	}

	rr = httptest.NewRecorder()
	h.HandleDeleteZuteilung(rr, mitID(httptest.NewRequest(http.MethodDelete, "/api/planung/zuteilungen/5", nil), "5"))
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}
	erwarteEreignis(t, "Cockpit", cockpit, live.ZuteilungGeloescht)
	erwarteEreignis(t, "Lehrkraft", lehrkraft, "")
}

// Der Vorschlag wird angesehen, ohne dass etwas gespeichert wird; übernommen wird genau, was er zeigt.
func TestVorschlag_ErstAnsehenDannUebernehmen(t *testing.T) {
	m := &store.MockStore{}
	m.GetMatrixDataFunc = func(context.Context, string) (*domain.MatrixData, error) {
		return &domain.MatrixData{Classes: []domain.Class{{ID: 1, Name: "5G1"}}, Subjects: []domain.Subject{{ID: "D"}, {ID: "M"}},
			CurriculumHours: []domain.CurriculumHour{{Grade: 5, Branch: "G", SubjectID: "M", HoursPerWeek: 4}, {Grade: 5, Branch: "G", SubjectID: "D", HoursPerWeek: 5}}}, nil
	}
	m.GetWishesFunc = func(context.Context, string) ([]domain.Wish, error) {
		return []domain.Wish{{UserID: 7, UserKuerzel: "PFL", ClassID: 1, SubjectID: "M", Priority: 2, SchoolYear: "27/28"}}, nil
	}
	hub, cockpit, lehrkraft := cockpitUndLehrkraft(t)
	h := &Handler{store: m, live: hub}

	v := erwarte[domain.Vorschlag](t, ausfuehren(h.HandleGetVorschlag, httptest.NewRequest(http.MethodGet, "/api/planung/vorschlag?year=27/28", nil)), http.StatusOK)
	if len(v.Zuteilungen) != 1 || v.Zuteilungen[0].UserKuerzel != "PFL" || len(v.Luecken) != 1 || m.Uebernommen != nil {
		t.Fatalf("Vorschlag %+v, schon gespeichert %+v", v, m.Uebernommen)
	}
	erwarteEreignis(t, "Cockpit", cockpit, "")

	body := strings.NewReader(`{"school_year":"27/28"}`)
	v = erwarte[domain.Vorschlag](t, ausfuehren(h.HandleVorschlagUebernehmen, httptest.NewRequest(http.MethodPost, "/api/planung/vorschlag", body)), http.StatusOK)
	if len(m.Uebernommen) != 1 || m.Uebernommen[0].UserID != 7 || len(v.Zuteilungen) != 1 {
		t.Fatalf("übernommen %+v", m.Uebernommen)
	}
	erwarteEreignis(t, "Cockpit", cockpit, live.Zuteilungen)
	erwarteEreignis(t, "Lehrkraft", lehrkraft, "")
}
