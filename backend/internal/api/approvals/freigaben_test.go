package approvals

// „Meine Freigaben“: Die angemeldete Stelle sieht ihre Anträge mit der eigenen Beteiligung, ohne
// Adressen und Notizen, und antwortet dort wie über den Link.

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"schul-orga/backend/internal/api/auth"
	"schul-orga/backend/internal/domain"

	"github.com/go-chi/chi/v5"
)

func alsStelle(h *Handler, methode, pfad, body, adresse string) *httptest.ResponseRecorder {
	r := chi.NewRouter()
	r.Get("/freigaben", h.MeineFreigaben)
	r.With(h.antraege.Antragsrecht(domain.RechtAntworten)).Post("/tasks/{id}/antwort", h.AntwortAlsStelle)
	req := httptest.NewRequest(methode, pfad, strings.NewReader(body))
	if adresse != "" {
		ctx := context.WithValue(req.Context(), auth.CtxUserEmail, adresse)
		req = req.WithContext(context.WithValue(ctx, auth.CtxUserRole, domain.RoleTeacher))
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestMeineFreigaben_Liste(t *testing.T) {
	h, m, _ := setupTestApprovalsHandler()
	m.MeineFreigabenFunc = func(_ context.Context, email string, _ int) ([]domain.Freigabe, error) {
		eigene := domain.TaskApproval{ID: 3, Role: "Hausmeister", Email: email, Status: domain.StatusPendingApproval}
		return []domain.Freigabe{{
			Antrag: domain.Task{ID: 7, Title: "Sportfest", InternalNotes: "nur intern", RequestorEmail: "lk@schule.test",
				Status: domain.StatusPendingApproval, Approvals: []domain.TaskApproval{eigene}},
			Beteiligung: eigene,
		}}, nil
	}
	w := alsStelle(h, http.MethodGet, "/freigaben", "", "hm@schule.test")
	body := w.Body.String()
	if w.Code != http.StatusOK || !strings.Contains(body, `"beteiligung":{"id":3,"stelle":"Hausmeister","status":"PendingApproval"}`) {
		t.Errorf("Status %d: %s", w.Code, body)
	}
	if !strings.Contains(body, `"darf":["sehen","kommentieren","antworten"]`) {
		t.Errorf("Rechte fehlen: %s", body)
	}
	for _, geheim := range []string{"nur intern", "hm@schule.test", "lk@schule.test"} {
		if strings.Contains(body, geheim) {
			t.Errorf("%q ausgeliefert: %s", geheim, body)
		}
	}
}

// antragInAbstimmung: hm@schule.test muss als Hausmeister zustimmen und bekommt ihn als Technik
// zur Kenntnis; die Zweigleitung ist jemand anderes.
func antragInAbstimmung(status domain.TaskStatus) func(context.Context, int) (*domain.Task, error) {
	return func(_ context.Context, id int) (*domain.Task, error) {
		return &domain.Task{ID: id, Status: status, Approvals: []domain.TaskApproval{
			{ID: 3, Role: "Hausmeister", Email: "HM@schule.test", Status: domain.StatusPendingApproval},
			{ID: 4, Role: "Technik", Email: "hm@schule.test", Status: domain.StatusNotified},
			{ID: 5, Role: "Zweigleitung", Email: "zl@schule.test", Status: domain.StatusPendingApproval},
		}}, nil
	}
}

func TestAntwortAlsStelle_Handler(t *testing.T) {
	h, m, _ := setupTestApprovalsHandler()
	m.GetTaskByIDFunc = antragInAbstimmung(domain.StatusPendingApproval)
	var gespeichert []string
	m.AntwortZurBeteiligungFunc = func(_ context.Context, id int, status domain.TaskStatus, text, _ string) error {
		gespeichert = append(gespeichert, fmt.Sprintf("%d %s %q", id, status, text))
		return nil
	}
	if w := alsStelle(h, http.MethodPost, "/tasks/7/antwort", `{"zustimmung":false,"text":" Halle belegt "}`, "hm@schule.test"); w.Code != http.StatusOK {
		t.Errorf("Einwand: %d %s", w.Code, w.Body)
	}
	if w := alsStelle(h, http.MethodPost, "/tasks/7/antwort", `{"zustimmung":false,"text":" "}`, "hm@schule.test"); w.Code != http.StatusBadRequest {
		t.Errorf("Einwand ohne Begründung: %d", w.Code)
	}
	if w := alsStelle(h, http.MethodPost, "/tasks/7/antwort", `{"zustimmung":true}`, "fremd@schule.test"); w.Code != http.StatusNotFound {
		t.Errorf("nicht beteiligt: %d, erwartet 404", w.Code)
	}
	// Nur die eigene Beteiligung, die zustimmen muss: nicht die zur Kenntnis, nicht die fremde.
	if len(gespeichert) != 1 || gespeichert[0] != `3 Rejected "Halle belegt"` {
		t.Errorf("gespeichert: %q", gespeichert)
	}

	for _, f := range []struct {
		err    error
		status int
	}{{domain.ErrUnveraendert, http.StatusOK}, {sql.ErrNoRows, http.StatusConflict}} {
		m.AntwortZurBeteiligungFunc = func(context.Context, int, domain.TaskStatus, string, string) error { return f.err }
		if w := alsStelle(h, http.MethodPost, "/tasks/7/antwort", `{"zustimmung":true}`, "hm@schule.test"); w.Code != f.status {
			t.Errorf("%v: %d, erwartet %d", f.err, w.Code, f.status)
		}
	}
}

// Nach der Entscheidung lässt schon die Rechteprüfung keine Antwort mehr durch.
func TestAntwortAlsStelle_NachDerEntscheidung(t *testing.T) {
	h, m, _ := setupTestApprovalsHandler()
	m.GetTaskByIDFunc = antragInAbstimmung(domain.StatusApproved)
	m.AntwortZurBeteiligungFunc = func(context.Context, int, domain.TaskStatus, string, string) error {
		t.Error("nach der Entscheidung gespeichert")
		return nil
	}
	if w := alsStelle(h, http.MethodPost, "/tasks/7/antwort", `{"zustimmung":true}`, "hm@schule.test"); w.Code != http.StatusConflict {
		t.Errorf("entschieden: %d, erwartet 409", w.Code)
	}
}
