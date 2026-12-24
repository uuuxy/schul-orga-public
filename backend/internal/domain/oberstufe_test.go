package domain

import (
	"slices"
	"strings"
	"testing"
)

func spalten(kurse []Kurs) string {
	namen := []string{}
	for _, k := range kurse {
		namen = append(namen, k.SubjectID+"="+k.Spalte)
	}
	return strings.Join(namen, " ")
}

func TestKursjahrgang_Einzeln(t *testing.T) {
	faelle := []struct {
		name string
		j    Kursjahrgang
		soll string
	}{
		{"E-Phase im Tutorium", Kursjahrgang{11, []Kurszahl{{SubjectID: "TUT", Kurse: 2, Stunden: 1}, {SubjectID: "D", Kurse: 2, Stunden: 3}}}, "TUT=ET1 TUT=ET2 D=ET1 D=ET2"},
		{"Q-Phase nach Art", Kursjahrgang{12, []Kurszahl{{SubjectID: "TUT", Kurse: 1, Stunden: 1}, {SubjectID: "D", Kurse: 2, Leistungskurse: 1, Stunden: 4}}}, "TUT=12T1 D=12GK1 D=12GK2 D=12LK1"},
		{"ohne Kurse", Kursjahrgang{13, []Kurszahl{{SubjectID: "D", Stunden: 4}}}, ""},
	}
	for _, f := range faelle {
		if got := spalten(f.j.Einzeln()); got != f.soll {
			t.Errorf("%s: %s, erwartet %s", f.name, got, f.soll)
		}
	}
	kurse := faelle[1].j.Einzeln()
	if kurse[1].Stunden != 4 || kurse[3].Stunden != 5 {
		t.Errorf("Stunden: Grundkurs %d, Leistungskurs %d; erwartet 4 und 5", kurse[1].Stunden, kurse[3].Stunden)
	}
}

// Was einzeln in der Datenbank steht, kommt als dieselbe Zahl zurück.
func TestKursjahrgaenge(t *testing.T) {
	faecher := []Subject{{ID: "AL", Name: "Arbeitslehre"}, {ID: "D", Name: "Deutsch"}, {ID: "KL", Name: "Klassenleitung"}, {ID: "TUT", Name: "Tutorium"}}
	q := Kursjahrgang{12, []Kurszahl{{"TUT", "Tutorium", 1, 0, 1}, {"D", "Deutsch", 2, 1, 3}}}
	jahrgaenge := Kursjahrgaenge(faecher, q.Einzeln())
	if len(jahrgaenge) != 3 || !slices.Equal(jahrgaenge[1].Kurse, q.Kurse) {
		t.Fatalf("%+v, erwartet Q1/Q2 wie eingetragen: %+v", jahrgaenge, q)
	}
	if e := jahrgaenge[0].Kurse; !slices.Equal(e, []Kurszahl{{"TUT", "Tutorium", 0, 0, 1}, {"D", "Deutsch", 0, 0, 3}}) {
		t.Errorf("E-Phase ohne Kurse: %+v, erwartet das Tutorium zuerst und die üblichen Stunden", e)
	}
	if d := jahrgaenge[2].Kurse[1]; d.Stunden != 4 {
		t.Errorf("Deutsch in Q3/Q4 hat üblich 4 Stunden, nicht %d", d.Stunden)
	}
}

func TestFolgejahrKlassen_Oberstufe(t *testing.T) {
	kurs := func(id, jahrgang int, name string) Class {
		return Class{ID: id, Name: name, GradeLevel: jahrgang, SchoolType: Oberstufe}
	}
	alte := []Class{{ID: 1, Name: "10g1", GradeLevel: 10}, kurs(2, 11, "ET1"), kurs(3, 12, "12GK1"), kurs(4, 12, "12T1"), kurs(5, 13, "13GK1")}
	namen := []string{}
	for _, k := range FolgejahrKlassen(alte, func(int, string) bool { return false }) {
		namen = append(namen, k.Name)
		if k.Name == "13GK1" && (k.Aus != 3 || k.GradeLevel != 13 || k.SchoolType != Oberstufe) {
			t.Errorf("13GK1 folgt auf 12GK1: %+v", k)
		}
	}
	if got := strings.Join(namen, " "); got != "ET1 12GK1 13GK1 12T1 13T1" {
		t.Errorf("Spalten im neuen Jahr: %s", got)
	}
}
