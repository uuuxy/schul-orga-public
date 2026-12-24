package stunden

import (
	"testing"

	"schul-orga/backend/internal/domain"
)

func zahl(f float64) *float64 { return &f }

func TestSoll(t *testing.T) {
	cases := []struct {
		name string
		in   domain.LehrkraftStunden
		want *float64
	}{
		{"ohne Deputat kein Soll", domain.LehrkraftStunden{Reduzierung: 2}, nil},
		{"Deputat minus Reduzierung", domain.LehrkraftStunden{Deputat: zahl(25.5), Reduzierung: 2}, zahl(23.5)},
		{"nie unter null", domain.LehrkraftStunden{Deputat: zahl(3), Reduzierung: 5}, zahl(0)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := Soll(c.in)
			if (got == nil) != (c.want == nil) || (got != nil && *got != *c.want) {
				t.Fatalf("Soll = %v, want %v", got, c.want)
			}
		})
	}
}

func matrix() *domain.MatrixData {
	return &domain.MatrixData{
		Classes: []domain.Class{
			{ID: 1, Name: "5g1"}, {ID: 2, Name: "7r2"}, {ID: 3, Name: "10g1"}, {ID: 4, Name: "Kurs"},
			{ID: 5, Name: "12GK1", SchoolType: domain.Oberstufe}, {ID: 6, Name: "12GK2", SchoolType: domain.Oberstufe},
		},
		Subjects: []domain.Subject{
			{ID: "M"}, {ID: "KL", IsSpecialRole: true},
		},
		CurriculumHours: []domain.CurriculumHour{
			{Grade: 5, Branch: "G", SubjectID: "M", HoursPerWeek: 5},
			{Grade: 7, Branch: "r", SubjectID: "m", HoursPerWeek: 4},
			{Grade: 10, Branch: "G", SubjectID: "M", HoursPerWeek: 3},
		},
		Kurse: []domain.Kurs{{ClassID: 5, SubjectID: "M", Stunden: 4}},
	}
}

func TestNeueTafel(t *testing.T) {
	tafel := NeueTafel(matrix())
	cases := []struct {
		classID int
		fach    string
		want    int
	}{
		{1, "M", 5},  // Stundentafel Jahrgang 5, Gymnasialzweig
		{2, "M", 4},  // Zweig und Fach ohne Rücksicht auf Groß- und Kleinschreibung
		{3, "M", 3},  // zweistelliger Jahrgang
		{4, "M", 0},  // kein Jahrgang im Namen
		{1, "KL", 0}, // die Klassenleitung steht nicht in der Stundentafel
		{5, "M", 4},  // ein Kurs der Oberstufe bringt seine Stunden mit
		{6, "M", 0},  // so viele Kurse hat das Fach nicht
	}
	for _, c := range cases {
		if got := tafel.Stunden(c.classID, c.fach); got != c.want {
			t.Errorf("Stunden(%d, %s) = %d, want %d", c.classID, c.fach, got, c.want)
		}
	}
	if got := tafel.JeZelle()["1-M"]; got != 5 {
		t.Errorf(`JeZelle()["1-M"] = %d, want 5`, got)
	}
}
