package approvals

// Eine Stelle beteiligen: über ihre ID, mit Person und Vertretung aus den Einstellungen, auf
// demselben Weg wie beim Einreichen (tasks.Beteiligung). Die Mail schickt der Melder.

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"schul-orga/backend/internal/api/auth"
	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/mail"
	"schul-orga/backend/internal/store"

	"github.com/go-chi/chi/v5"
)

func beteiligen(h *Handler, body string) *httptest.ResponseRecorder {
	r := chi.NewRouter()
	r.With(h.antraege.Antragsrecht(domain.RechtBeteiligen)).Post("/tasks/{id}/approvals", h.Beteiligen)
	req := httptest.NewRequest(http.MethodPost, "/tasks/7/approvals", strings.NewReader(body))
	ctx := context.WithValue(req.Context(), auth.CtxUserEmail, "sl@schule.test")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req.WithContext(context.WithValue(ctx, auth.CtxUserRole, domain.RoleAdmin)))
	return w
}

// abteilungenUndAntrag: Antrag 7 der Klasse 8G1 mit dem Sekretariat; Hausmeister mit Vertretung,
// Presse zur Kenntnis, Technik ohne Adresse, zwei Zweige.
func abteilungenUndAntrag(m *store.MockStore, status domain.TaskStatus) {
	abteilungen := map[string]domain.Department{
		"role_hausmeister":        {Name: "Hausmeister", Art: "stelle", ManagerEmail: "hm@schule.test", Vertretung: "hm2@schule.test"},
		"role_presse":             {Name: "Presse / Öffentlichkeit", Art: "stelle", ManagerEmail: "presse@schule.test", ZurKenntnis: true},
		"role_technik":            {Name: "Technik", Art: "stelle"},
		"role_sekretariat":        {Name: "Sekretariat", Art: "stelle", ManagerEmail: "sek@schule.test"},
		domain.StelleZweigleitung: {Name: "Zweigleitung", Art: "stelle", ManagerEmail: "zl@schule.test"},
		"gymnasium":               {Name: "Gymnasium", Art: "zweig", ManagerEmail: "gym@schule.test", Vertretung: "gym2@schule.test"},
		"realschule":              {Name: "Realschule", Art: "zweig", ManagerEmail: "rs@schule.test"},
	}
	m.GetDepartmentByIDFunc = func(_ context.Context, id string) (*domain.Department, error) {
		if d, ok := abteilungen[id]; ok {
			d.ID = id
			return &d, nil
		}
		return nil, nil
	}
	m.GetTaskByIDFunc = func(_ context.Context, id int) (*domain.Task, error) {
		return &domain.Task{ID: id, Status: status, Class: "8G1", Approvals: []domain.TaskApproval{
			{Role: "Sekretariat", Email: "sek@schule.test", Status: domain.StatusPendingApproval},
		}}, nil
	}
}

func TestStelleBeteiligen(t *testing.T) {
	h, m, n := setupTestApprovalsHandler()
	abteilungenUndAntrag(m, domain.StatusOpen)
	var angelegt []string
	m.CreateTaskApprovalFunc = func(_ context.Context, a domain.TaskApproval, wer string) error {
		angelegt = append(angelegt, fmt.Sprintf("%s|%s|%s|%s|%s", a.Role, a.Email, a.Vertretung, a.Status, wer))
		return nil
	}
	gemailt := 0
	n.SendenFunc = func(string, mail.Nachricht) error {
		gemailt++
		return nil
	}
	for _, f := range []struct {
		body   string
		status int
	}{
		{`{"stelle":"role_hausmeister"}`, http.StatusOK},
		{`{"stelle":"role_presse"}`, http.StatusOK},
		{`{"stelle":"branch_manager"}`, http.StatusOK},
		{`{"stelle":"gymnasium"}`, http.StatusOK},
		{`{"stelle":"role_technik"}`, http.StatusBadRequest},
		{`{"stelle":"gibt_es_nicht"}`, http.StatusBadRequest},
		{`{"stelle":"role_sekretariat"}`, http.StatusConflict},
	} {
		if w := beteiligen(h, f.body); w.Code != f.status {
			t.Errorf("%s: %d %s, erwartet %d", f.body, w.Code, w.Body, f.status)
		}
	}
	want := []string{
		"Hausmeister|hm@schule.test|hm2@schule.test|PendingApproval|sl@schule.test",
		"Presse / Öffentlichkeit|presse@schule.test||Notified|sl@schule.test",
		"Zweigleitung|zl@schule.test||PendingApproval|sl@schule.test",
		"Zweigleitung Gymnasium|gym@schule.test|gym2@schule.test|PendingApproval|sl@schule.test",
	}
	if !slices.Equal(angelegt, want) {
		t.Errorf("angelegt:\n%s\nerwartet:\n%s", strings.Join(angelegt, "\n"), strings.Join(want, "\n"))
	}
	if gemailt != 0 {
		t.Errorf("%d Mails aus dem Handler, erwartet keine (der Melder schickt sie)", gemailt)
	}
}

func TestStelleBeteiligen_Fehler(t *testing.T) {
	h, m, _ := setupTestApprovalsHandler()
	abteilungenUndAntrag(m, domain.StatusOpen)
	for _, f := range []struct {
		err    error
		status int
	}{{errors.New("db weg"), http.StatusInternalServerError}, {domain.ErrNotEditable, http.StatusConflict}} {
		m.CreateTaskApprovalFunc = func(context.Context, domain.TaskApproval, string) error { return f.err }
		if w := beteiligen(h, `{"stelle":"role_hausmeister"}`); w.Code != f.status {
			t.Errorf("%v: %d, erwartet %d", f.err, w.Code, f.status)
		}
	}
	abteilungenUndAntrag(m, domain.StatusApproved)
	if w := beteiligen(h, `{"stelle":"role_hausmeister"}`); w.Code != http.StatusConflict {
		t.Errorf("nach der Entscheidung: %d, erwartet 409", w.Code)
	}
	abteilungenUndAntrag(m, domain.StatusOpen)
	m.GetDepartmentByIDFunc = func(context.Context, string) (*domain.Department, error) { return nil, errors.New("db weg") }
	if w := beteiligen(h, `{"stelle":"role_hausmeister"}`); w.Code != http.StatusInternalServerError {
		t.Errorf("Stelle nicht geladen: %d %s, erwartet 500", w.Code, w.Body)
	}
}

// Eine Stelle wieder herausnehmen: Ihr Name steht in der Adresse, bei „Presse / Öffentlichkeit“ mit
// einem Schrägstrich darin.
func TestStelleEntfernen(t *testing.T) {
	h, m, _ := setupTestApprovalsHandler()
	abteilungenUndAntrag(m, domain.StatusPendingApproval)
	r := chi.NewRouter()
	r.With(h.antraege.Antragsrecht(domain.RechtBeteiligen)).Delete("/tasks/{id}/approvals/{role}", h.Entfernen)
	for pfad, rolle := range map[string]string{
		"Sekretariat":                        "Sekretariat",
		"Zweigleitung%20Gymnasium":           "Zweigleitung Gymnasium",
		"Presse%20%2F%20%C3%96ffentlichkeit": "Presse / Öffentlichkeit",
		"100%25":                             "100%",
	} {
		entfernt := ""
		m.DeleteTaskApprovalFunc = func(_ context.Context, id int, role, wer string) error {
			entfernt = fmt.Sprintf("%d|%s|%s", id, role, wer)
			return nil
		}
		req := httptest.NewRequest(http.MethodDelete, "/tasks/7/approvals/"+pfad, nil)
		ctx := context.WithValue(req.Context(), auth.CtxUserEmail, "sl@schule.test")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req.WithContext(context.WithValue(ctx, auth.CtxUserRole, domain.RoleAdmin)))
		if want := "7|" + rolle + "|sl@schule.test"; w.Code != http.StatusOK || entfernt != want {
			t.Errorf("%s: %d, entfernt %q, erwartet %q", pfad, w.Code, entfernt, want)
		}
	}
}
