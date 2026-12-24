package api

import (
	"testing"

	"schul-orga/backend/internal/domain"
)

// Die Klassen des neuen Schuljahres sind andere Zeilen als die des alten, auch bei gleichem Namen.
func TestFolgeklassen(t *testing.T) {
	alte := []domain.Class{{ID: 1, Name: "5g1"}, {ID: 2, Name: "6g1"}, {ID: 3, Name: "6r1"}, {ID: 4, Name: "10g1"}}
	neu := &domain.MatrixData{
		Classes:  []domain.Class{{ID: 11, Name: "5g1"}, {ID: 12, Name: "6g1"}},
		Subjects: []domain.Subject{{ID: "M", Name: "Mathematik"}},
	}
	got := folgeklassen([]domain.Zuteilung{
		{UserID: 9, ClassID: 1, SubjectID: "M"}, // 5g1 → 6g1
		{UserID: 9, ClassID: 2, SubjectID: "M"}, // 6g1 → 7g1, die es nicht gibt
		{UserID: 9, ClassID: 3, SubjectID: "M"}, // 6r1 → Ende der Stufe
		{UserID: 9, ClassID: 4, SubjectID: "M"}, // 10g1 → Ende der Stufe
		{UserID: 7, ClassID: 1, SubjectID: "M"}, // Kollegin
	}, 9, alte, neu)
	if len(got) != 1 || got[0].KlasseID != 12 || got[0].KlasseAlt != "5g1" || got[0].Fach != "Mathematik" {
		t.Fatalf("expected only 5g1 → 6g1 of the new year, got %+v", got)
	}
}
