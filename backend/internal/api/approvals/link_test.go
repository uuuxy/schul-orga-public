package approvals

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"schul-orga/backend/internal/api/live"
	"schul-orga/backend/internal/api/tasks"
	"schul-orga/backend/internal/api/uploads"
	"schul-orga/backend/internal/config"
	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/mail"
	"schul-orga/backend/internal/store"
)

// setupTestApprovalsHandler: Handler mit Attrappen. Den Stand des Antrags prüfen die Store-Tests
// gegen die echte Datenbank (store/beteiligung_test.go).
func setupTestApprovalsHandler() (*Handler, *store.MockStore, *mail.MockNotifier) {
	mockStore := &store.MockStore{}
	mockNotifier := &mail.MockNotifier{}
	cfg := &config.Config{}
	tasksHandler := tasks.NewHandler(mockStore, mockNotifier, cfg, live.NeuerHub())
	return NewHandler(mockStore, tasksHandler, uploads.NewHandler(mockStore, cfg)), mockStore, mockNotifier
}

// beteiligung: der Link "link-zweigleitung" gehört zur offenen Zustimmung der Zweigleitung an
// Antrag 7, der in Abstimmung ist.
func beteiligung(m *store.MockStore) *[]string {
	var antworten []string
	m.GetTaskByIDFunc = func(_ context.Context, id int) (*domain.Task, error) {
		return &domain.Task{ID: id, Status: domain.StatusPendingApproval}, nil
	}
	m.GetApprovalByTokenFunc = func(ctx context.Context, token string) (*domain.TaskApproval, error) {
		if token != "link-zweigleitung" {
			return nil, sql.ErrNoRows
		}
		return &domain.TaskApproval{ID: 3, TaskID: 7, Role: "Zweigleitung", Email: "zweig@schule.test", Status: domain.StatusPendingApproval, CreatedAt: time.Now()}, nil
	}
	m.AntwortZurBeteiligungFunc = func(_ context.Context, id int, status domain.TaskStatus, comment, wer string) error {
		antworten = append(antworten, fmt.Sprintf("%d %s: %s%s", id, status, comment, wer))
		return nil
	}
	return &antworten
}

func post(h http.HandlerFunc, body string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h(w, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)))
	return w
}

func TestAntwortUeberLink_ZustimmungUndEinwand(t *testing.T) {
	h, m, _ := setupTestApprovalsHandler()
	antworten := beteiligung(m)
	if w := post(h.AntwortZumLink, `{"token":"link-zweigleitung","zustimmung":true,"text":"passt"}`); w.Code != http.StatusOK {
		t.Fatalf("Zustimmung: %d %s", w.Code, w.Body)
	}
	if w := post(h.AntwortZumLink, `{"token":"link-zweigleitung","text":" Klassenarbeit "}`); w.Code != http.StatusOK {
		t.Fatalf("Einwand: %d %s", w.Code, w.Body)
	}

	if strings.Join(*antworten, " | ") != "3 Approved: passt | 3 Rejected: Klassenarbeit" {
		t.Errorf("Antworten: %q", *antworten)
	}
}

func TestAntwortUeberLink_UngueltigOderOhneLink(t *testing.T) {
	h, m, _ := setupTestApprovalsHandler()
	antworten := beteiligung(m)

	for _, body := range []string{`{"zustimmung":true}`, `{"token":"fremd","zustimmung":true}`, `{"token":"fremd","text":"x"}`} {
		if w := post(h.AntwortZumLink, body); w.Code != http.StatusNotFound {
			t.Errorf("%s: %d, erwartet 404", body, w.Code)
		}
	}
	if len(*antworten) != 0 {
		t.Errorf("gespeichert trotz ungültigem Link: %q", *antworten)
	}
}

// Antwortet die Datenbank nicht, ist der Link nicht ungültig: Ein zweiter Versuch hilft.
func TestLink_StoerungIstKeinUngueltigerLink(t *testing.T) {
	h, m, _ := setupTestApprovalsHandler()
	beteiligung(m)
	m.GetTaskByIDFunc = func(context.Context, int) (*domain.Task, error) { return nil, errors.New("db weg") }
	if w := post(h.AntwortZumLink, `{"token":"link-zweigleitung","zustimmung":true}`); w.Code != http.StatusInternalServerError {
		t.Errorf("Antrag nicht geladen: %d %s, erwartet 500", w.Code, w.Body)
	}
	m.GetApprovalByTokenFunc = func(context.Context, string) (*domain.TaskApproval, error) { return nil, errors.New("db weg") }
	if w := post(h.AntwortZumLink, `{"token":"link-zweigleitung","zustimmung":true}`); w.Code != http.StatusInternalServerError {
		t.Errorf("Beteiligung nicht geladen: %d %s, erwartet 500", w.Code, w.Body)
	}
}

// Nach der Entscheidung nimmt der Link keine Antwort mehr an: schon die Rechteprüfung nicht
// (domain.RechteZumLink), und der Store auch dann nicht, wenn inzwischen entschieden wurde.
func TestAntwortUeberLink_NachDerEntscheidung(t *testing.T) {
	h, m, _ := setupTestApprovalsHandler()
	antworten := beteiligung(m)
	m.GetTaskByIDFunc = func(_ context.Context, id int) (*domain.Task, error) {
		return &domain.Task{ID: id, Status: domain.StatusApproved}, nil
	}
	if w := post(h.AntwortZumLink, `{"token":"link-zweigleitung","zustimmung":true}`); w.Code != http.StatusConflict {
		t.Errorf("Antwort nach der Entscheidung: %d, erwartet 409", w.Code)
	}
	if len(*antworten) != 0 {
		t.Errorf("trotzdem gespeichert: %v", *antworten)
	}

	beteiligung(m)
	m.AntwortZurBeteiligungFunc = func(context.Context, int, domain.TaskStatus, string, string) error {
		return sql.ErrNoRows
	}
	if w := post(h.AntwortZumLink, `{"token":"link-zweigleitung","zustimmung":true}`); w.Code != http.StatusConflict {
		t.Errorf("inzwischen entschieden: %d, erwartet 409", w.Code)
	}
}
