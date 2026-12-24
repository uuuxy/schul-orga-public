package approvals

// Die Link-Seite einer Stelle: Sie zeigt den Antrag mit ihrer eigenen Beteiligung, vor und nach
// ihrer Antwort. Ein Einwand braucht eine Begründung, ein doppelter Klick gilt als gespeichert.

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"schul-orga/backend/internal/domain"

	"github.com/go-chi/chi/v5"
)

func TestLinkSeite_ZeigtDieEigeneBeteiligung(t *testing.T) {
	h, m, _ := setupTestApprovalsHandler()
	beantwortet := time.Now()
	m.GetApprovalByTokenFunc = func(context.Context, string) (*domain.TaskApproval, error) {
		return &domain.TaskApproval{ID: 3, TaskID: 7, Role: "Hausmeister", Email: "hm@schule.test", Status: domain.StatusRejected,
			Comment: "Halle belegt", ResolvedAt: &beantwortet}, nil
	}
	m.GetTaskByIDFunc = func(_ context.Context, id int) (*domain.Task, error) {
		return &domain.Task{ID: id, Title: "Sportfest", InternalNotes: "nur intern", TeacherCode: "MUE", Attachments: []domain.Attachment{
			{ID: 9, TaskID: id, Filename: "plan.pdf", Path: "attachments/geheim.pdf", URL: "/api/tasks/7/anhaenge/9"},
		}}, nil
	}
	r := chi.NewRouter()
	r.Get("/tasks/approve/{token}", h.AntragZumLink)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/tasks/approve/link-hm", nil))

	var antwort domain.BeteiligtenTaskDTO
	if err := json.Unmarshal(w.Body.Bytes(), &antwort); err != nil || w.Code != http.StatusOK {
		t.Fatalf("Status %d: %v", w.Code, err)
	}
	b := antwort.Beteiligung
	if b == nil || b.ID != 3 || b.Stelle != "Hausmeister" || b.Status != domain.StatusRejected || b.Kommentar != "Halle belegt" || b.Beantwortet == nil {
		t.Errorf("eigene Beteiligung: %+v", b)
	}
	if body := w.Body.String(); strings.Contains(body, "hm@schule.test") || strings.Contains(body, "nur intern") || strings.Contains(body, "geheim") {
		t.Errorf("Adresse, Notizen oder Ablageort ausgeliefert: %s", body)
	}
	// Ohne Anmeldung holt die Stelle die Anhänge über denselben Link.
	if a := antwort.Attachments; antwort.TeacherCode != "MUE" || len(a) != 1 || a[0].URL != "/api/tasks/approve/link-hm/anhaenge/9" {
		t.Errorf("Kürzel %q, Anhänge %+v", antwort.TeacherCode, a)
	}
}

// Vorher nahm das Backend einen Einwand ohne Begründung an; nur die Seite prüfte das Feld.
func TestAntwortUeberLink_EinwandBrauchtBegruendung(t *testing.T) {
	h, m, _ := setupTestApprovalsHandler()
	antworten := beteiligung(m)
	if w := post(h.AntwortZumLink, `{"token":"link-zweigleitung","text":"   "}`); w.Code != http.StatusBadRequest {
		t.Errorf("Einwand ohne Begründung: %d, erwartet 400", w.Code)
	}
	if len(*antworten) != 0 {
		t.Errorf("gespeichert: %q", *antworten)
	}
}

func TestAntwortUeberLink_DoppelterKlick(t *testing.T) {
	h, m, _ := setupTestApprovalsHandler()
	beteiligung(m)
	m.AntwortZurBeteiligungFunc = func(context.Context, int, domain.TaskStatus, string, string) error {
		return domain.ErrUnveraendert
	}
	if w := post(h.AntwortZumLink, `{"token":"link-zweigleitung","zustimmung":true}`); w.Code != http.StatusOK {
		t.Errorf("dieselbe Antwort noch einmal: %d, erwartet 200", w.Code)
	}
}

// Auch über den Link kann die Stelle nachfragen; im Verlauf steht, für welche Stelle, und sie selbst
// bekommt keine Mail über ihren eigenen Kommentar (wer: ihre Adresse).
func TestKommentarUeberLink(t *testing.T) {
	h, m, _ := setupTestApprovalsHandler()
	beteiligung(m)
	var geschrieben string
	m.KommentarSchreibenFunc = func(_ context.Context, id int, stelle, text, wer string) error {
		geschrieben = fmt.Sprintf("%d %s %s %s", id, stelle, text, wer)
		return nil
	}
	if w := post(h.KommentarZumLink, `{"token":"link-zweigleitung","text":" Fahren alle mit? "}`); w.Code != http.StatusOK || geschrieben != "7 Zweigleitung Fahren alle mit? zweig@schule.test" {
		t.Errorf("%d, geschrieben %q", w.Code, geschrieben)
	}
	if w := post(h.KommentarZumLink, `{"token":"fremd","text":"x"}`); w.Code != http.StatusNotFound {
		t.Errorf("fremder Link: %d, erwartet 404", w.Code)
	}
}
