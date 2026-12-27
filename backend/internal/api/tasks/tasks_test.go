package tasks

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"schul-orga/backend/internal/api/auth"
	"schul-orga/backend/internal/api/live"
	"schul-orga/backend/internal/config"
	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/mail"
	"schul-orga/backend/internal/store"

	"github.com/go-chi/chi/v5"
)

func setupTestHandler() (*Handler, *store.MockStore) {
	mockStore := &store.MockStore{}
	mockStore.GetCategoriesFunc = func(context.Context) ([]domain.Category, error) {
		arten := []domain.Category{}
		for _, name := range []string{"Sonstiges", "Wanderzettel", "Raumänderung", "Veranstaltung", domain.ArtTagesexkursion, domain.ArtMitteilung, domain.ArtUnterrichtsbesuch} {
			arten = append(arten, domain.Category{Name: name})
		}
		return arten, nil
	}
	mockNotifier := &mail.MockNotifier{}
	cfg := &config.Config{
		Paths: config.PathConfig{
			UploadDir: "tmp",
		},
	}

	sse := live.NeuerHub()

	h := NewHandler(mockStore, mockNotifier, cfg, sse)
	return h, mockStore
}

func TestCreateTask(t *testing.T) {
	h, m := setupTestHandler()

	m.CreateTaskWithAttachmentsFunc = func(ctx context.Context, task domain.Task, ids []int, beteiligte []domain.TaskApproval) (int, error) {
		return 123, nil
	}

	termin := time.Now().AddDate(0, 0, 30)
	task := domain.Task{
		Title:          "Test Task",
		TeacherCode:    "TEST",
		RequestorEmail: "test@schule.test",
		Category:       "Sonstiges",
		Class:          "9a",
		DueDate:        &termin,
	}
	w := antragStellen(h, task)

	if w.Code != http.StatusCreated {
		t.Errorf("Expected status Created, got %v", w.Code)
	}

	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}
	if resp["id"] == nil || resp["id"].(float64) == 0 {
		t.Error("Expected non-zero ID")
	}
}

// Wer hinter dem Antrag steht, sagt das Kollegium, nicht die Anfrage. Wer kein Kürzel hat, etwa das
// Sekretariat, steht mit seinem Namen aus der Adresse da.
func TestCreateTask_WerDahintersteht(t *testing.T) {
	for kuerzel, soll := range map[string]string{"TES": "TES", "": "test"} {
		h, m := setupTestHandler()
		if kuerzel != "" {
			m.Lehrkraefte = []domain.Lehrkraft{{ID: 1, Email: "test@schule.test", Kuerzel: kuerzel}}
		}
		var gespeichert domain.Task
		m.CreateTaskWithAttachmentsFunc = func(_ context.Context, task domain.Task, _ []int, _ []domain.TaskApproval) (int, error) {
			gespeichert = task
			return 1, nil
		}
		termin := time.Now().AddDate(0, 0, 30)
		w := antragStellen(h, domain.Task{Title: "Projekttag", Category: "Sonstiges", Class: "5a", DueDate: &termin,
			TeacherCode: "FREMD", RequestorEmail: "andere@schule.test"})
		if w.Code != http.StatusCreated || !strings.EqualFold(gespeichert.TeacherCode, soll) || gespeichert.RequestorEmail != "test@schule.test" {
			t.Errorf("Kürzel %q: %d, gespeichert als %q von %q", kuerzel, w.Code, gespeichert.TeacherCode, gespeichert.RequestorEmail)
		}
	}
}

func TestCreateTask_BusinessLogic(t *testing.T) {
	h, _ := setupTestHandler()

	// Scenario: Negative costs (alles andere stimmt, damit wirklich die Kosten scheitern)
	termin := time.Now().AddDate(0, 0, 30)
	w := antragStellen(h, domain.Task{
		Title:    "Negative Cost Trip",
		Category: "Wanderzettel",
		Class:    "5a",
		DueDate:  &termin,
		Details:  `{"cost": "-50"}`,
	})

	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "negativ") {
		t.Errorf("Expected status BadRequest for negative costs, got %v: %s", w.Code, w.Body.String())
	}
}

// Heißt die Antragsart inzwischen anders, wüsste niemand mehr, welche Stellen gefragt sind: Der Antrag
// geht nicht durch, statt still ohne sie zu bleiben.
func TestCreateTask_AntragsartGibtEsNichtMehr(t *testing.T) {
	h, m := setupTestHandler()
	m.CreateTaskWithAttachmentsFunc = func(context.Context, domain.Task, []int, []domain.TaskApproval) (int, error) {
		t.Error("gespeichert")
		return 1, nil
	}
	termin := time.Now().AddDate(0, 0, 30)
	antrag := domain.Task{Title: "Raum tauschen", Category: "Raumtausch", Class: "5a", DueDate: &termin}
	if w := antragStellen(h, antrag); w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), "„Raumtausch“ gibt es nicht mehr") {
		t.Errorf("Antwort %d %s", w.Code, w.Body)
	}
	m.GetCategoriesFunc = func(context.Context) ([]domain.Category, error) { return nil, errors.New("weg") }
	if w := antragStellen(h, antrag); w.Code != http.StatusInternalServerError {
		t.Errorf("ohne Datenbank: %d %s", w.Code, w.Body)
	}
}

// Das Datum ist in jeder Antragsart Pflicht, auch wenn ein Programm das Formular umgeht. Die
// Meldung nennt das Feld, das Formular zeigt sie am Datum.
func TestCreateTask_OhneDatum(t *testing.T) {
	h, m := setupTestHandler()
	m.CreateTaskWithAttachmentsFunc = func(context.Context, domain.Task, []int, []domain.TaskApproval) (int, error) {
		t.Error("ohne Datum gespeichert")
		return 1, nil
	}

	w := antragStellen(h, domain.Task{Title: "Projekttag", Category: "Sonstiges", Class: "5a"})

	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "Datum fehlt") {
		t.Errorf("Status %d, erwartet 400 mit „Datum fehlt“: %s", w.Code, w.Body.String())
	}
}

// Die Bestätigungen (Qualifikationen, Klassenarbeitsplan) gehören zum Ausflug: Die Tagesexkursion
// braucht sie, die Veranstaltung nicht (bis 22.11.2026 verlangte der Server sie auch dort).
func TestCreateTask_Bestaetigungen(t *testing.T) {
	faelle := []struct {
		art  string
		want int
	}{
		{"Tagesexkursion", http.StatusBadRequest},
		{"Veranstaltung", http.StatusCreated},
	}
	for _, f := range faelle {
		t.Run(f.art, func(t *testing.T) {
			h, m := setupTestHandler()
			m.CreateTaskWithAttachmentsFunc = func(context.Context, domain.Task, []int, []domain.TaskApproval) (int, error) {
				return 1, nil
			}
			termin := time.Now().AddDate(0, 0, 30)
			w := antragStellen(h, domain.Task{Title: "Schulfest", Category: f.art, Class: "5a", DueDate: &termin})
			if w.Code != f.want {
				t.Errorf("Status %d, erwartet %d: %s", w.Code, f.want, w.Body.String())
			}
		})
	}
}

// antragStellen schickt einen Antrag, wie ihn das Formular einer angemeldeten Lehrkraft schickt.
func antragStellen(h *Handler, task domain.Task) *httptest.ResponseRecorder {
	body, _ := json.Marshal(task)
	req, _ := http.NewRequest("POST", "/tasks", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(context.WithValue(req.Context(), auth.CtxUserEmail, "test@schule.test"))
	w := httptest.NewRecorder()
	h.CreateTask(w, req)
	return w
}

func TestGetTasks(t *testing.T) {
	h, m := setupTestHandler()

	m.GetTasksPaginatedFunc = func(ctx context.Context, filter domain.TaskFilter, page, limit int) (*domain.PaginatedTasks, error) {
		return &domain.PaginatedTasks{
			Data: []domain.Task{
				{ID: 1, Title: "T1", Status: domain.StatusOpen},
			},
			Meta: domain.PaginationMeta{TotalItems: 1},
		}, nil
	}

	req, _ := http.NewRequest("GET", "/tasks", nil)
	w := httptest.NewRecorder()

	h.GetTasks(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status OK, got %v", w.Code)
	}

	var result domain.PaginatedTasks
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatalf("Failed to unmarshal paginated response: %v", err)
	}
	if len(result.Data) != 1 {
		t.Errorf("Expected 1 task, got %d", len(result.Data))
	}
	if result.Meta.TotalItems != 1 {
		t.Errorf("Expected TotalItems 1, got %d", result.Meta.TotalItems)
	}
}

func TestUpdateTaskStatus(t *testing.T) {
	h, m := setupTestHandler()

	statusUpdated := false
	m.UpdateTaskStatusFunc = func(ctx context.Context, id int, bisher, status domain.TaskStatus, reason, wer string) error {
		if id == 1 && status == domain.StatusApproved && wer == "admin@schule.test" {
			statusUpdated = true
		}
		return nil
	}

	m.GetTaskByIDFunc = func(ctx context.Context, id int) (*domain.Task, error) {
		if id == 1 {
			s := domain.StatusOpen
			if statusUpdated {
				s = domain.StatusApproved
			}
			return &domain.Task{ID: 1, Title: "T1", Status: s}, nil
		}
		return nil, nil
	}

	payload := map[string]string{"status": string(domain.StatusApproved)}
	body, _ := json.Marshal(payload)

	r := chi.NewRouter()
	r.With(mitAntrag(h)).Patch("/tasks/{id}/status", h.Entscheiden)

	req, _ := http.NewRequest("PATCH", "/tasks/1/status", bytes.NewBuffer(body))
	ctx := context.WithValue(req.Context(), auth.CtxUserRole, "admin")
	ctx = context.WithValue(ctx, auth.CtxUserEmail, "admin@schule.test") // steht im Verlauf
	req = req.WithContext(ctx)

	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status OK, got %v", w.Code)
	}

	updated, _ := m.GetTaskByID(context.Background(), 1)
	if updated.Status != domain.StatusApproved {
		t.Errorf("Expected status Approved, got %s", updated.Status)
	}
}

// Kam der Antrag schon einmal an, ist das für das Formular ein Erfolg, ebenso mit seiner Nummer.
func TestCreateTask_AntwortDesStores(t *testing.T) {
	termin := time.Now().AddDate(0, 0, 30)
	for _, f := range []struct {
		fehler  error
		code    int
		antwort string
	}{
		{nil, http.StatusCreated, `{"id":7,"bekannt":false}`},
		{domain.ErrSchonEingereicht, http.StatusOK, `{"id":7,"bekannt":true}`},
		{domain.ErrAnhangFehlt, http.StatusConflict, "Ein Anhang ist nicht mehr da."},
		{errors.New("weg"), http.StatusInternalServerError, nichtGespeichert},
	} {
		h, m := setupTestHandler()
		m.CreateTaskWithAttachmentsFunc = func(context.Context, domain.Task, []int, []domain.TaskApproval) (int, error) { return 7, f.fehler }
		w := antragStellen(h, domain.Task{Title: "Projekttag", Category: "Sonstiges", Class: "5a", DueDate: &termin})
		if w.Code != f.code || !strings.Contains(w.Body.String(), f.antwort) {
			t.Errorf("%v: %d %s, erwartet %d %s", f.fehler, w.Code, w.Body.String(), f.code, f.antwort)
		}
	}
}
