package tasks

// Einen Antrag ändern über das Formular (aendern.go), mit der Rechteprüfung davor wie im
// Server: Lehrkraft und Schulleitung vor der Entscheidung, geprüft wie beim Einreichen.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"schul-orga/backend/internal/api/auth"
	"schul-orga/backend/internal/domain"

	"github.com/go-chi/chi/v5"
)

var (
	lehrkraftLK = domain.Person{Adresse: "lk@schule.test", Rolle: domain.RoleTeacher}
	leitungSL   = domain.Person{Adresse: "sl@schule.test", Rolle: domain.RoleAdmin}
	hausmeister = domain.Person{Adresse: "hm@schule.test", Rolle: domain.RoleTeacher}
)

// gespeicherterAntrag: eine Raumänderung von lk@schule.test mit zwei Anhängen, der Hausmeister
// hat schon zugestimmt.
func gespeicherterAntrag(status domain.TaskStatus) func(context.Context, int) (*domain.Task, error) {
	return func(_ context.Context, id int) (*domain.Task, error) {
		termin := time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC)
		return &domain.Task{ID: id, Title: "Raumänderung: B202", Class: "7a", TeacherCode: "LK",
			Category: "Raumänderung", RequestorEmail: "lk@schule.test", Status: status, DueDate: &termin,
			Details: `{"room_old":"A101","room_new":"B202"}`, InternalNotes: "nur intern",
			Attachments: []domain.Attachment{{ID: 5, Filename: "plan.pdf"}, {ID: 6, Filename: "alt.pdf"}},
			Approvals:   []domain.TaskApproval{{ID: 3, Role: "Hausmeister", Email: "hm@schule.test", Status: domain.StatusApproved}},
		}, nil
	}
}

// alsPerson schickt die Anfrage durch Antragsrecht(RechtBearbeiten) an den Handler.
func alsPerson(h *Handler, p domain.Person, methode string, eingabe any) *httptest.ResponseRecorder {
	r := chi.NewRouter()
	darf := r.With(h.Antragsrecht(domain.RechtBearbeiten))
	darf.Put("/tasks/{id}", h.UpdateTask)
	darf.Get("/tasks/{id}/formular", h.FormularLaden)
	pfad := "/tasks/1"
	if methode == http.MethodGet {
		pfad += "/formular"
	}
	body, _ := json.Marshal(eingabe)
	req := httptest.NewRequest(methode, pfad, bytes.NewReader(body))
	ctx := context.WithValue(req.Context(), auth.CtxUserEmail, p.Adresse)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req.WithContext(context.WithValue(ctx, auth.CtxUserRole, p.Rolle)))
	return w
}

// formular: was das Formular schickt, mit späterem Termin und anderem Raum; 6 fehlt, 9 ist neu.
// Antragsart, Antragsteller, Kürzel und Stand versucht es mitzuändern.
func formular() domain.Task {
	spaeter := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	return domain.Task{Title: "Raumänderung: C303", Class: "7a", DueDate: &spaeter,
		Details:     `{"room_new":"C303","room_old":"A101"}`,
		Attachments: []domain.Attachment{{ID: 5}, {ID: 9}}, Fassung: 2,
		Category: "Sonstiges", RequestorEmail: "fremd@schule.test", TeacherCode: "XX", Status: domain.StatusApproved}
}

func TestUpdateTask_LehrkraftAendertIhrenAntrag(t *testing.T) {
	h, m := setupTestHandler()
	m.GetTaskByIDFunc = gespeicherterAntrag(domain.StatusPendingApproval)
	var gespeichert domain.Task
	var anhaenge []int
	var aenderung domain.Ereignis
	m.UpdateTaskFunc = func(_ context.Context, task domain.Task, a []int, _ domain.Stellenwechsel, e domain.Ereignis) error {
		gespeichert, anhaenge, aenderung = task, a, e
		return nil
	}

	w := alsPerson(h, lehrkraftLK, http.MethodPut, formular())

	if w.Code != http.StatusOK {
		t.Fatalf("Status %d: %s", w.Code, w.Body.String())
	}
	if !slices.Equal(anhaenge, []int{5, 9}) {
		t.Errorf("Anhänge %v, erwartet den alten und den neuen [5 9]", anhaenge)
	}
	if gespeichert.Title != "Raumänderung: C303" || !strings.Contains(gespeichert.Details, "C303") || gespeichert.DueDate.Day() != 10 {
		t.Errorf("nicht übernommen: %q %q %v", gespeichert.Title, gespeichert.Details, gespeichert.DueDate)
	}
	if gespeichert.Category != "Raumänderung" || gespeichert.RequestorEmail != "lk@schule.test" || gespeichert.TeacherCode != "LK" || gespeichert.Status != domain.StatusPendingApproval {
		t.Errorf("überschrieben: %q %q %q %q", gespeichert.Category, gespeichert.RequestorEmail, gespeichert.TeacherCode, gespeichert.Status)
	}
	if gespeichert.Fassung != 2 {
		t.Errorf("Fassung %d, erwartet die aus dem Formular", gespeichert.Fassung)
	}
	if aenderung.Wer != "lk@schule.test" || aenderung.Text != "Titel, Termin, Angaben, 1 neuer Anhang, 1 Anhang entfernt" {
		t.Errorf("Verlauf: %+v", aenderung)
	}
}

// Wer ändern darf und wann; die übrigen Fälle stehen in domain.TestPruefenSagtWarum.
func TestUpdateTask_Rechte(t *testing.T) {
	faelle := []struct {
		name   string
		p      domain.Person
		status domain.TaskStatus
		want   int
	}{
		{"Lehrkraft vor der Entscheidung", lehrkraftLK, domain.StatusOpen, http.StatusOK},
		{"Schulleitung vor der Entscheidung", leitungSL, domain.StatusPendingApproval, http.StatusOK},
		{"Lehrkraft nach der Entscheidung", lehrkraftLK, domain.StatusApproved, http.StatusConflict},
		{"Stelle", hausmeister, domain.StatusOpen, http.StatusForbidden},
		{"fremde Lehrkraft", domain.Person{Adresse: "fremd@schule.test", Rolle: domain.RoleTeacher}, domain.StatusOpen, http.StatusNotFound},
	}
	for _, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			h, m := setupTestHandler()
			m.GetTaskByIDFunc = gespeicherterAntrag(f.status)
			if w := alsPerson(h, f.p, http.MethodPut, formular()); w.Code != f.want {
				t.Errorf("Status %d, erwartet %d: %s", w.Code, f.want, w.Body.String())
			}
		})
	}
}

// Geprüft wird wie beim Einreichen; was nicht passt, wird nicht gespeichert.
func TestUpdateTask_PrueftWieBeimEinreichen(t *testing.T) {
	faelle := []struct {
		name    string
		art     string
		aendern func(*domain.Task)
		want    string
	}{
		{"ohne Titel", "Raumänderung", func(t *domain.Task) { t.Title = " " }, "Titel fehlt"},
		{"ohne Klasse", "Raumänderung", func(t *domain.Task) { t.Class = "" }, "Klasse fehlt"},
		{"ohne Datum", "Raumänderung", func(t *domain.Task) { t.DueDate = nil }, "Datum fehlt"},
		{"Exkursion ohne Bestätigungen", "Tagesexkursion", func(*domain.Task) {}, "Klassenarbeitsplan"},
		{"Beginn ohne Ende", "Raumänderung", func(t *domain.Task) { t.Details = `{"start_time":"10:00"}` }, "beide Uhrzeiten"},
	}
	for _, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			h, m := setupTestHandler()
			laden := gespeicherterAntrag(domain.StatusOpen)
			m.GetTaskByIDFunc = func(ctx context.Context, id int) (*domain.Task, error) {
				a, err := laden(ctx, id)
				a.Category = f.art
				return a, err
			}
			m.UpdateTaskFunc = func(context.Context, domain.Task, []int, domain.Stellenwechsel, domain.Ereignis) error {
				t.Error("gespeichert trotz Fehler")
				return nil
			}
			eingabe := formular()
			f.aendern(&eingabe)
			w := alsPerson(h, lehrkraftLK, http.MethodPut, eingabe)
			if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), f.want) {
				t.Errorf("Status %d, erwartet 400 mit %q: %s", w.Code, f.want, w.Body.String())
			}
		})
	}
}

func TestUpdateTask_Fehler(t *testing.T) {
	faelle := []struct {
		name      string
		speichern error
		want      int
	}{
		{"neuer Anhang ist nicht mehr da", domain.ErrAnhangFehlt, http.StatusConflict},
		{"inzwischen entschieden", domain.ErrNotEditable, http.StatusConflict},
		{"inzwischen geändert", domain.ErrInzwischenAnders, http.StatusConflict},
		{"Datenbank", errors.New("weg"), http.StatusInternalServerError},
	}
	for _, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			h, m := setupTestHandler()
			m.GetTaskByIDFunc = gespeicherterAntrag(domain.StatusOpen)
			m.UpdateTaskFunc = func(context.Context, domain.Task, []int, domain.Stellenwechsel, domain.Ereignis) error {
				return f.speichern
			}
			if w := alsPerson(h, lehrkraftLK, http.MethodPut, formular()); w.Code != f.want {
				t.Errorf("Status %d, erwartet %d: %s", w.Code, f.want, w.Body.String())
			}
		})
	}
}

// Ändert sich die Klasse, wechselt die Zweigleitung mit. Lässt sich eine nicht laden, wird nichts
// gespeichert: Sonst fiele die alte weg, und gefragt würde jemand anderes.
func TestUpdateTask_AndereKlasseAndereZweigleitung(t *testing.T) {
	for _, stoerung := range []error{nil, errors.New("weg")} {
		h, m := setupTestHandler()
		laden := gespeicherterAntrag(domain.StatusPendingApproval)
		m.GetTaskByIDFunc = func(ctx context.Context, id int) (*domain.Task, error) {
			a, err := laden(ctx, id)
			a.Class, a.Approvals = "7R1", []domain.TaskApproval{{Role: "Zweigleitung Realschule", Status: domain.StatusPendingApproval}}
			return a, err
		}
		m.StellenFuerKategorieFunc = func(context.Context, string) ([]domain.Department, error) {
			return []domain.Department{{ID: domain.StelleZweigleitung, Name: "Zweigleitung", ManagerEmail: "zl@schule.test"}}, nil
		}
		m.GetDepartmentByIDFunc = func(_ context.Context, id string) (*domain.Department, error) {
			if id == "gymnasium" && stoerung != nil {
				return nil, stoerung
			}
			name := map[string]string{"gymnasium": "Gymnasium", "realschule": "Realschule"}[id]
			return &domain.Department{ID: id, Name: name, Art: domain.ArtZweig, ManagerEmail: id + "@schule.test"}, nil
		}
		var wechsel *domain.Stellenwechsel
		m.UpdateTaskFunc = func(_ context.Context, _ domain.Task, _ []int, s domain.Stellenwechsel, _ domain.Ereignis) error {
			wechsel = &s
			return nil
		}
		eingabe := formular()
		eingabe.Class = "7G1"
		w := alsPerson(h, lehrkraftLK, http.MethodPut, eingabe)
		if stoerung != nil {
			if w.Code != http.StatusInternalServerError || wechsel != nil {
				t.Errorf("Störung: Status %d, gespeichert %v", w.Code, wechsel != nil)
			}
			continue
		}
		if w.Code != http.StatusOK || wechsel == nil || !slices.Equal(wechsel.Weg, []string{"Zweigleitung Realschule"}) || len(wechsel.Dazu) != 1 {
			t.Fatalf("Status %d, Wechsel %+v", w.Code, wechsel)
		}
		if b := wechsel.Dazu[0]; b.Role != "Zweigleitung Gymnasium" || b.Email != "gymnasium@schule.test" || b.TaskID == 0 || b.Status != domain.StatusPendingApproval {
			t.Errorf("Neue Anfrage: %+v", b)
		}
	}
}

// Das Formular bekommt Angaben, Bestätigungen, Anhänge und die wievielte Fassung es ist, aber weder
// Notizen noch Beteiligte.
func TestFormularLaden(t *testing.T) {
	h, m := setupTestHandler()
	laden := gespeicherterAntrag(domain.StatusOpen)
	m.GetTaskByIDFunc = func(ctx context.Context, id int) (*domain.Task, error) {
		a, err := laden(ctx, id)
		a.Verlauf = []domain.Ereignis{{Art: domain.EreignisEingereicht}, {Art: domain.EreignisGeaendert}, {Art: domain.EreignisKommentar}, {Art: domain.EreignisGeaendert}}
		return a, err
	}
	w := alsPerson(h, lehrkraftLK, http.MethodGet, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("Status %d: %s", w.Code, w.Body.String())
	}
	var antwort map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &antwort); err != nil {
		t.Fatal(err)
	}
	if antwort["category"] != "Raumänderung" || !strings.Contains(antwort["details"].(string), "B202") || len(antwort["attachments"].([]any)) != 2 || antwort["fassung"] != 2.0 {
		t.Errorf("Formular unvollständig: %s", w.Body.String())
	}
	for _, feld := range []string{"internal_notes", "approvals", "verlauf"} {
		if _, da := antwort[feld]; da {
			t.Errorf("Feld %q gehört nicht ins Formular", feld)
		}
	}
	if w := alsPerson(h, hausmeister, http.MethodGet, nil); w.Code != http.StatusForbidden {
		t.Errorf("Stelle lädt das Formular: Status %d, erwartet 403", w.Code)
	}
}

// Was eine Änderung ändert, vergleicht die Angaben als JSON und den Termin als Tag.
func TestGeaenderteAngaben(t *testing.T) {
	laden := gespeicherterAntrag(domain.StatusOpen)
	alt, _ := laden(context.Background(), 1)
	gleich := *alt
	gleich.Details = `{"room_new": "B202", "room_old": "A101"}`
	morgens := alt.DueDate.Add(9 * time.Hour)
	gleich.DueDate = &morgens
	if got := geaenderteAngaben(*alt, gleich, []int{6, 5}); got != "" {
		t.Errorf("ohne Änderung: %q", got)
	}
	gleich.Description = "neu"
	if got := geaenderteAngaben(*alt, gleich, nil); got != "Beschreibung, 2 Anhänge entfernt" {
		t.Errorf("Beschreibung und alle Anhänge: %q", got)
	}
}
