package tasks

// Kommentare stehen im Verlauf für alle Beteiligten, die internen Notizen bleiben bei der
// Schulleitung und gehen nicht mehr mit der Anfrage-Mail an die Stellen.

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"schul-orga/backend/internal/api/auth"
	"schul-orga/backend/internal/api/live"
	"schul-orga/backend/internal/config"
	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/mail"
	"schul-orga/backend/internal/store"

	"github.com/go-chi/chi/v5"
)

func kommentieren(m *store.MockStore, koerper, adresse string) *httptest.ResponseRecorder {
	h := NewHandler(m, &mail.MockNotifier{}, &config.Config{}, live.NeuerHub())
	r := chi.NewRouter()
	r.With(mitAntrag(h)).Post("/tasks/{id}/kommentare", h.KommentarSchreiben)
	req := httptest.NewRequest(http.MethodPost, "/tasks/7/kommentare", strings.NewReader(koerper))
	if adresse != "" {
		req = req.WithContext(context.WithValue(req.Context(), auth.CtxUserEmail, adresse))
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestKommentarSchreiben(t *testing.T) {
	m := &store.MockStore{}
	m.GetTaskByIDFunc = func(_ context.Context, id int) (*domain.Task, error) {
		return &domain.Task{ID: id, RequestorEmail: "mueller@schule.test", Approvals: []domain.TaskApproval{{Role: "Hausmeister", Email: "hm@schule.test"}}}, nil
	}
	var geschrieben []string
	m.KommentarSchreibenFunc = func(_ context.Context, id int, stelle, text, wer string) error {
		geschrieben = append(geschrieben, fmt.Sprintf("%d %q %s %s", id, text, wer, stelle))
		return nil
	}
	for _, wer := range []string{"mueller@schule.test", "hm@schule.test"} {
		if w := kommentieren(m, `{"text":"  Bitte Raum 204 nehmen.  "}`, wer); w.Code != http.StatusOK {
			t.Errorf("%s: Status %d", wer, w.Code)
		}
	}
	// Bei einer Stelle steht dabei, für welche sie schreibt.
	if want := []string{`7 "Bitte Raum 204 nehmen." mueller@schule.test `, `7 "Bitte Raum 204 nehmen." hm@schule.test Hausmeister`}; !slices.Equal(geschrieben, want) {
		t.Errorf("geschrieben %q, erwartet %q", geschrieben, want)
	}
}

func TestKommentarSchreiben_Abgewiesen(t *testing.T) {
	for name, koerper := range map[string]string{
		"leer":    `{"text":"   "}`,
		"zu lang": `{"text":"` + strings.Repeat("ä", kommentarHoechstlaenge+1) + `"}`,
	} {
		m := &store.MockStore{}
		m.GetTaskByIDFunc = func(context.Context, int) (*domain.Task, error) { return &domain.Task{ID: 7}, nil }
		m.KommentarSchreibenFunc = func(context.Context, int, string, string, string) error {
			t.Errorf("%s: Kommentar geschrieben", name)
			return nil
		}
		if w := kommentieren(m, koerper, "sl@schule.test"); w.Code != http.StatusBadRequest {
			t.Errorf("%s: Status %d, erwartet 400", name, w.Code)
		}
	}
}

// Wer die Notizen anders vor sich hatte, überschreibt nichts: Er bekommt 409, und seine Oberfläche fügt
// beide Texte zusammen.
func TestNotizenSpeichern(t *testing.T) {
	m := &store.MockStore{}
	m.GetTaskByIDFunc = func(_ context.Context, id int) (*domain.Task, error) { return &domain.Task{ID: id}, nil }
	m.UpdateTaskNotesFunc = func(_ context.Context, id int, vorher, notes string) error {
		if vorher != "Halle frei" {
			return domain.ErrInzwischenAnders
		}
		if id != 7 || notes != "Halle frei, Bus bestellt" {
			t.Errorf("gespeichert: %d %q", id, notes)
		}
		return nil
	}
	h := NewHandler(m, &mail.MockNotifier{}, &config.Config{}, live.NeuerHub())
	r := chi.NewRouter()
	r.With(mitAntrag(h)).Patch("/tasks/{id}/notes", h.NotizenSpeichern)
	for koerper, erwartet := range map[string]int{
		`{"vorher":"Halle frei","notes":"Halle frei, Bus bestellt"}`: http.StatusOK,
		`{"vorher":"","notes":"Bus bestellt"}`:                       http.StatusConflict,
		`{"notes":"Bus bestellt"}`:                                   http.StatusConflict,
	} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodPatch, "/tasks/7/notes", strings.NewReader(koerper)))
		if w.Code != erwartet {
			t.Errorf("%s: %d %s, erwartet %d", koerper, w.Code, w.Body, erwartet)
		}
	}
}
