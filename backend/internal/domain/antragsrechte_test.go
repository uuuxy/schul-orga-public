package domain

import (
	"errors"
	"slices"
	"testing"
)

// antragMitStellen: Die Lehrkraft hat ihn gestellt, der Hausmeister muss zustimmen, die Technik
// bekommt ihn zur Kenntnis.
func antragMitStellen(status TaskStatus) *Task {
	return &Task{Status: status, RequestorEmail: "Mueller@schule.test", Approvals: []TaskApproval{
		{Role: "Hausmeister", Email: "hausmeister@schule.test", Status: StatusPendingApproval},
		{Role: "Technik", Email: "technik@schule.test", Status: StatusNotified},
	}}
}

var (
	lehrkraftMueller  = Person{Adresse: "mueller@schule.test", Rolle: RoleTeacher}
	stelleHausmeister = Person{Adresse: "HAUSMEISTER@schule.test", Rolle: RoleTeacher}
	stelleTechnik     = Person{Adresse: "technik@schule.test", Rolle: RoleTeacher}
	schulleitungStaff = Person{Adresse: "leitung@schule.test", Rolle: RoleStaff}
	fremdeLehrkraft   = Person{Adresse: "fremd@schule.test", Rolle: RoleTeacher}
)

func TestRechteAmAntrag(t *testing.T) {
	faelle := []struct {
		name   string
		p      Person
		status TaskStatus
		darf   []Recht
	}{
		{"Lehrkraft vor der Entscheidung", lehrkraftMueller, StatusPendingApproval, []Recht{RechtSehen, RechtKommentieren, RechtBearbeiten, RechtZurueckziehen}},
		{"Lehrkraft nach der Entscheidung", lehrkraftMueller, StatusApproved, []Recht{RechtSehen}},
		{"Lehrkraft nach dem Zurückziehen", lehrkraftMueller, StatusWithdrawn, []Recht{RechtSehen}},
		{"Stelle, die zustimmen muss", stelleHausmeister, StatusOpen, []Recht{RechtSehen, RechtKommentieren, RechtAntworten}},
		{"Stelle nach der Entscheidung", stelleHausmeister, StatusRejected, []Recht{RechtSehen}},
		{"Stelle, die es zur Kenntnis bekommt", stelleTechnik, StatusPendingApproval, []Recht{RechtSehen, RechtKommentieren}},
		{"Schulleitung vor der Entscheidung", schulleitungStaff, StatusPendingApproval, []Recht{
			RechtSehen, RechtIntern, RechtKommentieren, RechtBearbeiten, RechtEntscheiden, RechtBeteiligen}},
		{"Schulleitung nach der Entscheidung", schulleitungStaff, StatusApproved, []Recht{
			RechtSehen, RechtIntern, RechtKommentieren, RechtEntscheiden, RechtArchivieren}},
		{"Schulleitung nach dem Zurückziehen", schulleitungStaff, StatusWithdrawn, []Recht{RechtSehen, RechtIntern, RechtKommentieren}},
		{"Schulleitung bei unbekanntem Stand", schulleitungStaff, "Kaputt", []Recht{RechtSehen, RechtIntern, RechtKommentieren}},
		{"Admin ohne eigene Beteiligung", Person{Adresse: "admin@schule.test", Rolle: RoleAdmin}, StatusOpen, []Recht{
			RechtSehen, RechtIntern, RechtKommentieren, RechtBearbeiten, RechtEntscheiden, RechtBeteiligen}},
		{"Nicht beteiligt", fremdeLehrkraft, StatusOpen, []Recht{}},
		{"Zweigleitung ohne Schulleitungsrolle", Person{Adresse: "zweig@schule.test", Rolle: RoleTeacher}, StatusOpen, []Recht{}},
	}
	for _, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			if got := RechteAmAntrag(f.p, antragMitStellen(f.status)).Liste(); !slices.Equal(got, f.darf) {
				t.Errorf("darf %v, erwartet %v", got, f.darf)
			}
		})
	}
}

// Wer mehreres ist, hat die Rechte von allem: Die Schulleitung, die selbst zustimmen muss.
func TestRechteAmAntragVereinigtDieRollen(t *testing.T) {
	antrag := antragMitStellen(StatusPendingApproval)
	antrag.Approvals[0].Email = schulleitungStaff.Adresse
	r := RechteAmAntrag(schulleitungStaff, antrag)
	if !r.Darf(RechtEntscheiden) || !r.Darf(RechtAntworten) {
		t.Errorf("darf %v, erwartet entscheiden und antworten", r.Liste())
	}
}

// Ohne Adresse ist niemand Lehrkraft oder Stelle, auch nicht an Anträgen und Beteiligungen,
// denen die Adresse fehlt (alte Zeilen der Zweigleitung).
func TestRechteOhneAdresse(t *testing.T) {
	antrag := antragMitStellen(StatusOpen)
	antrag.RequestorEmail = ""
	antrag.Approvals[0].Email = ""
	if got := RechteAmAntrag(Person{Adresse: " ", Rolle: RoleTeacher}, antrag).Liste(); len(got) != 0 {
		t.Errorf("darf %v, erwartet nichts", got)
	}
}

// Der Link aus der Mail macht zur Stelle mit genau dieser Beteiligung, ohne Adresse.
func TestRechteZumLink(t *testing.T) {
	antrag := antragMitStellen(StatusOpen)
	if got := RechteZumLink(TaskApproval{Status: StatusApproved}, antrag).Liste(); !slices.Equal(got, []Recht{RechtSehen, RechtKommentieren, RechtAntworten}) {
		t.Errorf("darf %v", got)
	}
	if got := RechteZumLink(TaskApproval{Status: StatusNotified}, antrag).Liste(); !slices.Equal(got, []Recht{RechtSehen, RechtKommentieren}) {
		t.Errorf("zur Kenntnis: darf %v", got)
	}
}

func TestPruefenSagtWarum(t *testing.T) {
	faelle := []struct {
		name   string
		p      Person
		status TaskStatus
		recht  Recht
		want   error
	}{
		{"nicht beteiligt", fremdeLehrkraft, StatusOpen, RechtSehen, ErrNichtBeteiligt},
		{"Lehrkraft entscheidet nicht", lehrkraftMueller, StatusOpen, RechtEntscheiden, ErrKeinRecht},
		{"Stelle sieht keine Notizen", stelleHausmeister, StatusOpen, RechtIntern, ErrKeinRecht},
		{"unbekanntes Recht", schulleitungStaff, StatusOpen, Recht("loeschen"), ErrKeinRecht},
		{"Zurückziehen nach der Entscheidung", lehrkraftMueller, StatusRejected, RechtZurueckziehen, ErrNichtImStand},
		{"Archivieren vor der Entscheidung", schulleitungStaff, StatusOpen, RechtArchivieren, ErrNichtImStand},
		{"Entscheiden nach dem Zurückziehen", schulleitungStaff, StatusWithdrawn, RechtEntscheiden, ErrNichtImStand},
		{"Bearbeiten in Abstimmung", schulleitungStaff, StatusPendingApproval, RechtBearbeiten, nil},
		{"Lehrkraft bearbeitet ihren Antrag", lehrkraftMueller, StatusOpen, RechtBearbeiten, nil},
		{"Lehrkraft bearbeitet nach der Entscheidung", lehrkraftMueller, StatusApproved, RechtBearbeiten, ErrNichtImStand},
		{"Lehrkraft bearbeitet nach dem Zurückziehen", lehrkraftMueller, StatusWithdrawn, RechtBearbeiten, ErrNichtImStand},
		{"Stelle bearbeitet nicht", stelleHausmeister, StatusOpen, RechtBearbeiten, ErrKeinRecht},
	}
	for _, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			if got := RechteAmAntrag(f.p, antragMitStellen(f.status)).Pruefen(f.recht); !errors.Is(got, f.want) {
				t.Errorf("Pruefen(%s) = %v, erwartet %v", f.recht, got, f.want)
			}
		})
	}
}

// Jedes Recht steht in der Regeltabelle und in der Liste, nichts doppelt.
func TestRegelnVollstaendig(t *testing.T) {
	if len(regeln) != len(alleRechte) {
		t.Fatalf("%d Regeln, %d Rechte in der Liste", len(regeln), len(alleRechte))
	}
	for _, recht := range alleRechte {
		if _, ok := regeln[recht]; !ok {
			t.Errorf("keine Regel für %q", recht)
		}
	}
}

// Wer eine Stelle vertritt, hat ihre Rechte: sehen, kommentieren und antworten.
func TestRechteDerVertretung(t *testing.T) {
	antrag := antragMitStellen(StatusPendingApproval)
	antrag.Approvals[0].Vertretung = "Stellvertreter@schule.test"
	got := RechteAmAntrag(Person{Adresse: "stellvertreter@schule.test", Rolle: RoleTeacher}, antrag).Liste()
	if !slices.Equal(got, []Recht{RechtSehen, RechtKommentieren, RechtAntworten}) {
		t.Errorf("darf %v", got)
	}
}
