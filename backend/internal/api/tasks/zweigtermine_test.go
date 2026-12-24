package tasks

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"schul-orga/backend/internal/api/auth"
	"schul-orga/backend/internal/domain"
)

// Wer welche Termine sieht, hängt am eigenen Konto; ein gemeinsames Passwort gibt es nicht mehr.
func TestGetZweigtermine(t *testing.T) {
	h, m := setupTestHandler()
	m.GetDepartmentsFunc = func(context.Context) ([]domain.Department, error) {
		return []domain.Department{
			{ID: "gymnasium", Name: "Gymnasium", Art: domain.ArtZweig, ManagerEmail: "gym@schule.test", Vertretung: "vertretung@schule.test"},
			{ID: "unterstufe", Name: "Unterstufe", Art: domain.ArtZweig},
			{ID: "role_hausmeister", Name: "Hausmeister", Art: "stelle", ManagerEmail: "haus@schule.test"},
		}, nil
	}
	m.SchultermineFunc = func(context.Context, string, string) ([]domain.Schultermin, error) {
		return []domain.Schultermin{
			{Title: "Zoo", Class: "5a", Zweige: []string{"unterstufe"}},
			{Title: "Museum", Class: "5a, 7G1", Zweige: []string{"unterstufe", "gymnasium"}},
			{Title: "Sommerfest", Zweige: []string{}}, // ohne Klasse: die ganze Schule
			{Title: "Theater", Class: "AG", Zweige: []string{}},
		}, nil
	}

	faelle := []struct {
		name, adresse, rolle, anfrage string
		status                        int
		zweige, termine               []string
	}{
		{"Zweigleitung", "gym@schule.test", domain.RoleTeacher, "von=2027-01-01", 200, []string{"Gymnasium"}, []string{"Museum", "Sommerfest"}},
		{"Vertretung", "Vertretung@schule.test", domain.RoleTeacher, "von=2027-01-01&bis=2027-02-01", 200, []string{"Gymnasium"}, []string{"Museum", "Sommerfest"}},
		{"Schulleitung", "leitung@schule.test", domain.RoleStaff, "von=2027-01-01", 200, []string{"Unterstufe", "Gymnasium"}, []string{"Zoo", "Museum", "Sommerfest", "Theater"}},
		{"andere Stelle", "haus@schule.test", domain.RoleTeacher, "von=2027-01-01", 200, []string{}, []string{}},
		{"Lehrkraft", "lehrkraft@schule.test", domain.RoleTeacher, "von=2027-01-01", 200, []string{}, []string{}},
		{"nicht angemeldet", "", "", "von=2027-01-01", 401, nil, nil},
		{"ohne Zeitraum", "gym@schule.test", domain.RoleTeacher, "", 400, nil, nil},
		{"falsches Datum", "gym@schule.test", domain.RoleTeacher, "von=2027-01-01&bis=31.01.2027", 400, nil, nil},
	}
	for _, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/zweigtermine?"+f.anfrage, nil)
			ctx := context.WithValue(req.Context(), auth.CtxUserEmail, f.adresse)
			ctx = context.WithValue(ctx, auth.CtxUserRole, f.rolle)
			rr := httptest.NewRecorder()
			h.GetZweigtermine(rr, req.WithContext(ctx))
			if rr.Code != f.status {
				t.Fatalf("Status %d, erwartet %d: %s", rr.Code, f.status, rr.Body)
			}
			if f.status != http.StatusOK {
				return
			}
			var antwort zweigtermineAntwort
			if err := json.Unmarshal(rr.Body.Bytes(), &antwort); err != nil {
				t.Fatal(err)
			}
			zweige, termine := []string{}, []string{}
			for _, z := range antwort.Zweige {
				zweige = append(zweige, z.Name)
			}
			for _, termin := range antwort.Termine {
				termine = append(termine, termin.Title)
			}
			if !slices.Equal(zweige, f.zweige) || !slices.Equal(termine, f.termine) {
				t.Errorf("Zweige %v, Termine %v; erwartet %v, %v", zweige, termine, f.zweige, f.termine)
			}
		})
	}
}
