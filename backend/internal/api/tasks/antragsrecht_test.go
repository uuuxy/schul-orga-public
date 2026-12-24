package tasks

// Die Rechteprüfung der Routen eines Antrags: Wer nicht beteiligt ist, erfährt nicht, dass es ihn
// gibt (404); wer beteiligt ist, aber nicht so, bekommt 403; was im Stand nicht geht, 409.

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"schul-orga/backend/internal/api/auth"
	"schul-orga/backend/internal/domain"

	"github.com/go-chi/chi/v5"
)

// antragFuerRechte: gestellt von lk@schule.test, der Hausmeister muss zustimmen.
func antragFuerRechte(status domain.TaskStatus) func(context.Context, int) (*domain.Task, error) {
	return func(_ context.Context, id int) (*domain.Task, error) {
		if id == 404 {
			return nil, sql.ErrNoRows
		}
		if id == 500 {
			return nil, errors.New("db weg")
		}
		return &domain.Task{ID: id, Status: status, RequestorEmail: "lk@schule.test", Approvals: []domain.TaskApproval{
			{ID: 3, Role: "Hausmeister", Email: "hm@schule.test", Status: domain.StatusPendingApproval},
		}}, nil
	}
}

func mitRecht(h *Handler, recht domain.Recht, pfad string, p domain.Person) (*httptest.ResponseRecorder, *domain.Task) {
	var geladen *domain.Task
	r := chi.NewRouter()
	r.With(h.Antragsrecht(recht)).Post("/tasks/{id}", func(w http.ResponseWriter, r *http.Request) {
		geladen = AntragAus(r)
		w.WriteHeader(http.StatusNoContent)
	})
	req := httptest.NewRequest(http.MethodPost, pfad, nil)
	ctx := context.WithValue(req.Context(), auth.CtxUserEmail, p.Adresse)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req.WithContext(context.WithValue(ctx, auth.CtxUserRole, p.Rolle)))
	return w, geladen
}

func TestAntragsrecht(t *testing.T) {
	lehrkraft := domain.Person{Adresse: "lk@schule.test", Rolle: domain.RoleTeacher}
	stelle := domain.Person{Adresse: "hm@schule.test", Rolle: domain.RoleTeacher}
	leitung := domain.Person{Adresse: "sl@schule.test", Rolle: domain.RoleAdmin}
	faelle := []struct {
		name   string
		status domain.TaskStatus
		recht  domain.Recht
		pfad   string
		p      domain.Person
		want   int
		text   string
	}{
		{"ungültige ID", domain.StatusOpen, domain.RechtSehen, "/tasks/x", leitung, http.StatusNotFound, keinAntrag},
		{"unbekannter Antrag", domain.StatusOpen, domain.RechtSehen, "/tasks/404", leitung, http.StatusNotFound, keinAntrag},
		{"Storefehler", domain.StatusOpen, domain.RechtSehen, "/tasks/500", leitung, http.StatusInternalServerError, "nicht geladen"},
		{"nicht beteiligt", domain.StatusOpen, domain.RechtSehen, "/tasks/7", domain.Person{Adresse: "x@schule.test", Rolle: domain.RoleTeacher}, http.StatusNotFound, keinAntrag},
		{"Lehrkraft entscheidet nicht", domain.StatusOpen, domain.RechtEntscheiden, "/tasks/7", lehrkraft, http.StatusForbidden, "nicht"},
		{"Stelle liest keine Notizen", domain.StatusOpen, domain.RechtIntern, "/tasks/7", stelle, http.StatusForbidden, "nicht"},
		{"Zurückgezogenes entscheidet niemand", domain.StatusWithdrawn, domain.RechtEntscheiden, "/tasks/7", leitung, http.StatusConflict, "zurückgezogen"},
		{"Zurückziehen nach der Entscheidung", domain.StatusRejected, domain.RechtZurueckziehen, "/tasks/7", lehrkraft, http.StatusConflict, "schon entschieden"},
		{"Archivieren vor der Entscheidung", domain.StatusOpen, domain.RechtArchivieren, "/tasks/7", leitung, http.StatusConflict, "noch nicht entschieden"},
		{"Schulleitung bearbeitet in Abstimmung", domain.StatusPendingApproval, domain.RechtBearbeiten, "/tasks/7", leitung, http.StatusNoContent, ""},
		{"Lehrkraft zieht zurück", domain.StatusOpen, domain.RechtZurueckziehen, "/tasks/7", lehrkraft, http.StatusNoContent, ""},
		{"Stelle antwortet", domain.StatusPendingApproval, domain.RechtAntworten, "/tasks/7", stelle, http.StatusNoContent, ""},
	}
	for _, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			h, m := setupTestHandler()
			m.GetTaskByIDFunc = antragFuerRechte(f.status)
			w, geladen := mitRecht(h, f.recht, f.pfad, f.p)
			if w.Code != f.want || !strings.Contains(w.Body.String(), f.text) {
				t.Fatalf("Status %d %s, erwartet %d mit %q", w.Code, w.Body, f.want, f.text)
			}
			if (f.want == http.StatusNoContent) != (geladen != nil && geladen.ID == 7) {
				t.Errorf("Antrag im Kontext: %v", geladen)
			}
		})
	}
}

// Die Listen der Schulleitung geben jedem Antrag mit, was sie an ihm darf.
func TestListenMitRechten(t *testing.T) {
	h, m := setupTestHandler()
	m.GetTasksPaginatedFunc = func(_ context.Context, filter domain.TaskFilter, _, _ int) (*domain.PaginatedTasks, error) {
		if !filter.Archiv {
			t.Error("?archiv=true kommt nicht im Filter an")
		}
		return &domain.PaginatedTasks{Data: []domain.Task{{ID: 1, Status: domain.StatusApproved}, {ID: 2, Status: domain.StatusWithdrawn}}}, nil
	}
	req := httptest.NewRequest(http.MethodGet, "/tasks?archiv=true", nil)
	req = req.WithContext(context.WithValue(req.Context(), auth.CtxUserRole, domain.RoleStaff))
	w := httptest.NewRecorder()
	h.GetTasks(w, req)
	body := w.Body.String()
	for _, erwartet := range []string{
		`"darf":["sehen","intern","kommentieren","entscheiden","archivieren"]`,
		`"darf":["sehen","intern","kommentieren"]`,
	} {
		if !strings.Contains(body, erwartet) {
			t.Errorf("%s fehlt: %s", erwartet, body)
		}
	}
}
