package tasks

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"schul-orga/backend/internal/api/auth"
	"schul-orga/backend/internal/domain"

	"github.com/go-chi/chi/v5"
)

func TestGetMyTasks_OhneAnmeldung(t *testing.T) {
	h, _ := setupTestHandler()
	rr := httptest.NewRecorder()
	h.GetMyTasks(rr, httptest.NewRequest(http.MethodGet, "/api/tasks/mine", nil))
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("Status %d, erwartet 401", rr.Code)
	}
}

func TestGetMyTasks_ZeigtNurBereinigteFelder(t *testing.T) {
	h, m := setupTestHandler()
	entschieden := time.Date(2026, 11, 5, 10, 0, 0, 0, time.UTC)
	var gefragtNach string
	m.GetTasksByRequestorFunc = func(ctx context.Context, email string, limit int) ([]domain.Task, error) {
		gefragtNach = email
		return []domain.Task{{
			ID:             7,
			Title:          "Wandertag",
			Status:         domain.StatusApproved,
			Category:       "Tagesexkursion",
			TeacherCode:    "MUE",
			RequestorEmail: email,
			InternalNotes:  "nur für die Schulleitung",
			DecisionAt:     &entschieden,
			Approvals: []domain.TaskApproval{{
				Role: "Zweigleitung", Email: "zweig@schule.test", Status: domain.StatusRejected, Comment: "Klassenarbeit",
			}},
			Verlauf: []domain.Ereignis{
				{Art: domain.EreignisEingereicht, Wer: email},
				{Art: domain.EreignisEinwand, Stelle: "Zweigleitung", Text: "Klassenarbeit", Wer: "zweig@schule.test", Zeit: &entschieden},
			},
		}}, nil
	}

	req := httptest.NewRequest(http.MethodGet, "/api/tasks/mine", nil)
	req = req.WithContext(context.WithValue(req.Context(), auth.CtxUserEmail, "mueller@schule.test"))
	rr := httptest.NewRecorder()
	h.GetMyTasks(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("Status %d, erwartet 200: %s", rr.Code, rr.Body.String())
	}
	if gefragtNach != "mueller@schule.test" {
		t.Errorf("Store mit %q gefragt, erwartet die E-Mail aus der Sitzung", gefragtNach)
	}
	body := rr.Body.String()
	for _, verboten := range []string{"nur für die Schulleitung", "zweig@schule.test", "mueller@schule.test"} {
		if strings.Contains(body, verboten) {
			t.Errorf("Antwort enthält %q – das gehört nicht in die Sicht der Lehrkraft", verboten)
		}
	}

	var liste []domain.BeteiligtenTaskDTO
	if err := json.Unmarshal(rr.Body.Bytes(), &liste); err != nil {
		t.Fatalf("Antwort kein JSON-Array: %v", err)
	}
	if len(liste) != 1 || liste[0].ID != 7 || liste[0].DecisionAt == nil {
		t.Fatalf("unerwarteter Inhalt: %+v", liste)
	}
	// Den Einwand sieht die Lehrkraft wie jede Beteiligte im Verlauf, nur die Adresse nicht.
	if v := liste[0].Verlauf; len(v) != 2 || v[1].Art != domain.EreignisEinwand || v[1].Stelle != "Zweigleitung" ||
		v[1].Text != "Klassenarbeit" || v[1].Zeit == nil {
		t.Errorf("Verlauf fehlt oder unvollständig: %+v", v)
	}
}

func TestGetMyTasks_LeereListeIstArray(t *testing.T) {
	h, _ := setupTestHandler()
	req := httptest.NewRequest(http.MethodGet, "/api/tasks/mine", nil)
	req = req.WithContext(context.WithValue(req.Context(), auth.CtxUserEmail, "neu@schule.test"))
	rr := httptest.NewRecorder()
	h.GetMyTasks(rr, req)
	if got := strings.TrimSpace(rr.Body.String()); got != "[]" {
		t.Errorf("leere Liste als %q, erwartet []", got)
	}
}

func TestGetMyTasks_Storefehler(t *testing.T) {
	h, m := setupTestHandler()
	m.GetTasksByRequestorFunc = func(ctx context.Context, email string, limit int) ([]domain.Task, error) {
		return nil, errors.New("db weg")
	}
	req := httptest.NewRequest(http.MethodGet, "/api/tasks/mine", nil)
	req = req.WithContext(context.WithValue(req.Context(), auth.CtxUserEmail, "a@schule.test"))
	rr := httptest.NewRecorder()
	h.GetMyTasks(rr, req)
	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("Status %d, erwartet 500", rr.Code)
	}
}

// zurueckziehen schickt die Anfrage durch dieselbe Rechteprüfung wie im Router (routes_antrag.go).
func zurueckziehen(h *Handler, id, email string) *httptest.ResponseRecorder {
	r := chi.NewRouter()
	r.With(h.Antragsrecht(domain.RechtZurueckziehen)).Post("/api/tasks/{id}/withdraw", h.WithdrawMyTask)
	req := httptest.NewRequest(http.MethodPost, "/api/tasks/"+id+"/withdraw", nil)
	ctx := context.WithValue(req.Context(), auth.CtxUserEmail, email)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req.WithContext(context.WithValue(ctx, auth.CtxUserRole, domain.RoleTeacher)))
	return rr
}

func TestWithdrawMyTask(t *testing.T) {
	tests := []struct {
		name     string
		id       string
		email    string
		status   domain.TaskStatus
		storeErr error
		want     int
	}{
		{"ungültige ID", "abc", "a@schule.test", domain.StatusOpen, nil, http.StatusNotFound},
		{"fremder Antrag", "7", "b@schule.test", domain.StatusOpen, nil, http.StatusNotFound},
		{"ohne Adresse", "7", "", domain.StatusOpen, nil, http.StatusNotFound},
		{"schon entschieden", "7", "a@schule.test", domain.StatusApproved, nil, http.StatusConflict},
		{"inzwischen entschieden", "7", "a@schule.test", domain.StatusOpen, domain.ErrNotEditable, http.StatusConflict},
		{"Storefehler", "7", "a@schule.test", domain.StatusOpen, errors.New("db weg"), http.StatusInternalServerError},
		{"zurückgezogen", "7", "A@Schule.test", domain.StatusPendingApproval, nil, http.StatusOK},
		{"zweimal geklickt", "7", "A@Schule.test", domain.StatusPendingApproval, domain.ErrWithdrawn, http.StatusOK},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h, m := setupTestHandler()
			m.GetTaskByIDFunc = func(_ context.Context, id int) (*domain.Task, error) {
				return &domain.Task{ID: id, Status: tt.status, RequestorEmail: "a@schule.test"}, nil
			}
			var gotID int
			var gotEmail string
			m.UpdateTaskStatusFunc = func(_ context.Context, taskID int, _, status domain.TaskStatus, _, wer string) error {
				gotID, gotEmail = taskID, wer
				if status != domain.StatusWithdrawn {
					t.Errorf("Status %q, erwartet zurückgezogen", status)
				}
				return tt.storeErr
			}
			rr := zurueckziehen(h, tt.id, tt.email)
			if rr.Code != tt.want {
				t.Fatalf("Status %d, erwartet %d (%s)", rr.Code, tt.want, rr.Body.String())
			}
			if tt.want == http.StatusOK && (gotID != 7 || gotEmail != "A@Schule.test") {
				t.Errorf("Store mit (%d, %q) gefragt, erwartet (7, Sitzungs-E-Mail)", gotID, gotEmail)
			}
			if tt.want == http.StatusNotFound && gotID != 0 {
				t.Errorf("Store gefragt, obwohl die Rechteprüfung ablehnt")
			}
		})
	}
}
