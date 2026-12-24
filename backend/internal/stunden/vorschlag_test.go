package stunden

import (
	"fmt"
	"reflect"
	"testing"

	"schul-orga/backend/internal/domain"
)

// Zwei Klassen im Jahrgang 5: Mathematik hat 5 Stunden, Deutsch 4, die Klassenleitung keine.
func planung() *domain.MatrixData {
	return &domain.MatrixData{
		Classes:  []domain.Class{{ID: 1, Name: "5g1"}, {ID: 2, Name: "5g2"}},
		Subjects: []domain.Subject{{ID: "D"}, {ID: "KL", IsSpecialRole: true}, {ID: "M"}},
		CurriculumHours: []domain.CurriculumHour{
			{Grade: 5, Branch: "G", SubjectID: "M", HoursPerWeek: 5}, {Grade: 5, Branch: "G", SubjectID: "D", HoursPerWeek: 4},
		},
	}
}

var personen = map[string]int{"ADL": 1, "BAC": 2, "CZE": 3}

func wunsch(kuerzel string, klasse int, fach string, stufe int) domain.Wish {
	return domain.Wish{UserID: personen[kuerzel], UserKuerzel: kuerzel, ClassID: klasse, SubjectID: fach, Priority: stufe, SchoolYear: "27/28"}
}

func vonHand(kuerzel string, klasse int, fach string) domain.Zuteilung {
	return domain.Zuteilung{UserID: personen[kuerzel], ClassID: klasse, SubjectID: fach, Herkunft: domain.HerkunftHand}
}

func mitSoll(kuerzel string, soll float64) domain.Planungslehrkraft {
	l := domain.Planungslehrkraft{Lehrkraft: domain.Lehrkraft{ID: personen[kuerzel], Kuerzel: kuerzel}}
	l.Deputat = &soll
	return l
}

// kurz: „1 M: ADL“ je Zelle, damit die Erwartung lesbar bleibt.
func kurz(v domain.Vorschlag) (zugeteilt, konflikte, voll, luecken []string) {
	for _, z := range v.Zuteilungen {
		zugeteilt = append(zugeteilt, fmt.Sprintf("%d %s: %s", z.ClassID, z.SubjectID, z.UserKuerzel))
	}
	liste := func(zellen []domain.OffeneZelle) (texte []string) {
		for _, z := range zellen {
			texte = append(texte, fmt.Sprintf("%d %s: %v", z.ClassID, z.SubjectID, z.Kuerzel))
		}
		return texte
	}
	return zugeteilt, liste(v.Konflikte), liste(v.Voll), liste(v.Luecken)
}

func TestVorschlagen(t *testing.T) {
	cases := []struct {
		name                                string
		wuensche                            []domain.Wish
		zuteilungen                         []domain.Zuteilung
		kollegium                           []domain.Planungslehrkraft
		zugeteilt, konflikte, voll, luecken []string
	}{
		{
			name:      "der stärkste Wunsch zählt, was niemand will, ist eine Lücke",
			wuensche:  []domain.Wish{wunsch("ADL", 1, "M", 1), wunsch("BAC", 1, "M", 2), wunsch("BAC", 2, "M", 3)},
			zugeteilt: []string{"1 M: ADL", "2 M: BAC"},
			luecken:   []string{"1 D: []", "2 D: []"},
		},
		{
			name:      "gleich starke Wünsche bleiben der Schulleitung",
			wuensche:  []domain.Wish{wunsch("BAC", 1, "M", 2), wunsch("ADL", 1, "M", 2), wunsch("CZE", 1, "M", 3)},
			konflikte: []string{"1 M: [ADL BAC]"},
			luecken:   []string{"1 D: []", "2 D: []", "2 M: []"},
		},
		{
			name: "niemand bekommt mehr als sein Soll, dann kommt der nächste Wunsch dran",
			wuensche: []domain.Wish{
				wunsch("ADL", 1, "M", 1), wunsch("ADL", 2, "M", 1), wunsch("BAC", 2, "M", 3), wunsch("ADL", 1, "D", 1),
			},
			kollegium: []domain.Planungslehrkraft{mitSoll("ADL", 9)},
			zugeteilt: []string{"1 D: ADL", "1 M: ADL", "2 M: BAC"},
			luecken:   []string{"2 D: []"},
		},
		{
			name:      "wollen es nur Lehrkräfte, die ihre Stunden haben, bleibt es offen",
			wuensche:  []domain.Wish{wunsch("ADL", 1, "M", 1), wunsch("ADL", 2, "M", 2)},
			kollegium: []domain.Planungslehrkraft{mitSoll("ADL", 5)},
			zugeteilt: []string{"1 M: ADL"},
			voll:      []string{"2 M: [ADL]"},
			luecken:   []string{"1 D: []", "2 D: []"},
		},
		{
			name:        "von Hand Zugeteiltes bleibt und zählt mit, der letzte Vorschlag nicht",
			wuensche:    []domain.Wish{wunsch("ADL", 2, "M", 1), wunsch("BAC", 1, "M", 1)},
			zuteilungen: []domain.Zuteilung{vonHand("ADL", 1, "M"), {UserID: 1, ClassID: 1, SubjectID: "D", Herkunft: domain.HerkunftVorschlag}},
			kollegium:   []domain.Planungslehrkraft{mitSoll("ADL", 9)},
			voll:        []string{"2 M: [ADL]"},
			luecken:     []string{"1 D: []", "2 D: []"},
		},
		{
			name:      "die Klassenleitung hat keine Stunden und passt immer",
			wuensche:  []domain.Wish{wunsch("ADL", 1, "KL", 1)},
			kollegium: []domain.Planungslehrkraft{mitSoll("ADL", 0)},
			zugeteilt: []string{"1 KL: ADL"},
			luecken:   []string{"1 D: []", "2 D: []", "1 M: []", "2 M: []"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			zugeteilt, konflikte, voll, luecken := kurz(Vorschlagen(planung(), c.wuensche, c.zuteilungen, c.kollegium))
			for _, p := range []struct {
				was       string
				got, want []string
			}{{"zugeteilt", zugeteilt, c.zugeteilt}, {"Konflikte", konflikte, c.konflikte}, {"voll", voll, c.voll}, {"Lücken", luecken, c.luecken}} {
				if !reflect.DeepEqual(p.got, p.want) {
					t.Errorf("%s = %q, erwartet %q", p.was, p.got, p.want)
				}
			}
		})
	}
}
