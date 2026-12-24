package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/store"
)

func TestHandleExportUntis_Smoke(t *testing.T) {
	mockStore := &store.MockStore{}
	mockStore.GetMatrixDataFunc = func(ctx context.Context, schoolYear string) (*domain.MatrixData, error) {
		return &domain.MatrixData{
			Classes: []domain.Class{
				{ID: 1, Name: "5G1", GradeLevel: 5, SchoolType: "Gymnasium"},
			},
			Subjects: []domain.Subject{
				{ID: "M"},
				{ID: "E"},
				{ID: "D"},
			},
			CurriculumHours: []domain.CurriculumHour{
				{Grade: 5, Branch: "G", SubjectID: "M", HoursPerWeek: 4},
				{Grade: 5, Branch: "G", SubjectID: "E", HoursPerWeek: 3},
			},
		}, nil
	}
	mockStore.GetZuteilungenFunc = func(ctx context.Context, schoolYear string) ([]domain.Zuteilung, error) {
		if schoolYear != "25/26" {
			t.Fatalf("unexpected school year: got %q want %q", schoolYear, "25/26")
		}
		return []domain.Zuteilung{
			{ClassID: 1, SubjectID: "M", UserKuerzel: "XYZ"},
			{ClassID: 1, SubjectID: "M", UserKuerzel: "ABC"},
		}, nil
	}

	h := &Handler{store: mockStore}
	req := httptest.NewRequest(http.MethodGet, "/api/export/untis?year=25/26", nil)
	res := httptest.NewRecorder()

	h.HandleExportUntis(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("unexpected status code: got %d want %d", res.Code, http.StatusOK)
	}
	if got := res.Header().Get("Content-Type"); !strings.Contains(got, "text/csv") {
		t.Fatalf("unexpected content type: %q", got)
	}

	body := res.Body.String()
	if !strings.Contains(body, "Klasse;Fach;Lehrer;Stunden") {
		t.Fatalf("missing CSV header, body=%q", body)
	}
	if !strings.Contains(body, "5G1;M;ABC, XYZ;4") {
		t.Fatalf("missing team-teaching export row, body=%q", body)
	}
	if !strings.Contains(body, "5G1;E;;3") {
		t.Fatalf("missing unassigned row with empty teacher field, body=%q", body)
	}
	if strings.Contains(body, "5G1;D;") {
		t.Fatalf("subject without curriculum hours should not be exported when curriculum is present, body=%q", body)
	}
	if strings.Contains(body, "N.N.") {
		t.Fatalf("placeholder teacher must not be used in untis export, body=%q", body)
	}
}
