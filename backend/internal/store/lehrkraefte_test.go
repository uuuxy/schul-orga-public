package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"testing"

	"schul-orga/backend/internal/domain"
)

func kollegium(t *testing.T, s *Store) string {
	t.Helper()
	liste, err := s.GetLehrkraefte(context.Background())
	pruefe(t, err)
	teile := make([]string, len(liste))
	for i, l := range liste {
		teile[i] = l.Kuerzel + "=" + l.Email
	}
	return strings.Join(teile, " ")
}

func eintragen(t *testing.T, s *Store, email, kuerzel string) domain.Lehrkraft {
	t.Helper()
	pruefe(t, s.SaveLehrkraft(context.Background(), domain.Lehrkraft{Email: email, Kuerzel: kuerzel}))
	l, err := s.GetLehrkraft(context.Background(), email)
	pruefe(t, err)
	return l
}

// Ein Kürzel gehört genau einer Lehrkraft. Wird sie entfernt, ist es frei; kommt sie zurück, ist sie
// dieselbe wie vorher, mit ihren Fächern und Wünschen.
func TestLehrkraft_EintragenEntfernenZurueckholen(t *testing.T) {
	s, ctx := NewTestStore(t), context.Background()
	mueller := eintragen(t, s, "mueller@schule.test", "MUE")
	pruefe(t, s.SetzeMeineFaecher(ctx, mueller.ID, []string{"M", "gibt_es_nicht"}))

	if err := s.SaveLehrkraft(ctx, domain.Lehrkraft{Email: "muench@schule.test", Kuerzel: "MUE"}); !errors.Is(err, domain.ErrDuplicate) {
		t.Fatalf("zweimal MUE: %v", err)
	}
	pruefe(t, s.SaveLehrkraft(ctx, domain.Lehrkraft{Email: "mueller@schule.test", Kuerzel: "MÜL", Vorname: "Anna", Nachname: "Müller"}))
	if l, err := s.GetLehrkraftNachKuerzel(ctx, " mül "); err != nil || l.ID != mueller.ID || l.Vorname != "Anna" {
		t.Fatalf("nach dem Ändern: %+v %v", l, err)
	}

	pruefe(t, s.DeleteLehrkraft(ctx, mueller.ID))
	if _, err := s.GetLehrkraft(ctx, "mueller@schule.test"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("entfernt, aber noch da: %v", err)
	}
	if err := s.DeleteLehrkraft(ctx, mueller.ID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("zweimal entfernt: %v", err)
	}
	eintragen(t, s, "muench@schule.test", "MÜL")
	zurueck := eintragen(t, s, "mueller@schule.test", "MUE")
	if zurueck.ID != mueller.ID || zurueck.Nachname != "Müller" {
		t.Errorf("zurückgeholt: %+v, erwartet die Zeile %d", zurueck, mueller.ID)
	}
	if faecher, err := s.GetMeineFaecher(ctx, zurueck.ID); err != nil || len(faecher) != 1 || faecher[0].Name != "Mathematik" {
		t.Errorf("Fächer nach der Rückkehr: %+v %v", faecher, err)
	}
	pruefe(t, s.DeleteLehrkraft(ctx, mueller.ID)) // ein zweites Mal: vorher scheiterte es an der alten Adresse
}

// Der Import der Fächer kennt nur Kürzel. Trägt die Schulleitung später die Adresse dazu ein,
// behält die Lehrkraft ihre Fächer und Zuteilungen, auch wenn es ihre Zeile schon gab.
func TestLehrkraft_AusDemFaecherimport(t *testing.T) {
	s, ctx := NewTestStore(t), context.Background()
	pruefe(t, s.SetzeKlassenzahl(ctx, "26/27", gruppe(5, "G", 2), false))
	web := eintragen(t, s, "weber@schule.test", "WEB")
	pruefe(t, s.SetzeMeineFaecher(ctx, web.ID, []string{"E"}))
	liste := []domain.Fachzuordnung{
		{Kuerzel: "WEB", FachID: "D"}, {Kuerzel: "NEU", FachID: "M"}, {Kuerzel: "NEU", FachID: "M"}, {Kuerzel: "ALT", FachID: "D"}}
	for _, erwartet := range []string{"ALT NEU", ""} { // beim zweiten Mal kennt das Kollegium sie schon
		if dazu, err := s.FaecherImportieren(ctx, liste); err != nil || dazu == nil || strings.Join(dazu, " ") != erwartet {
			t.Errorf("neue Kürzel %#v, %v, erwartet %q", dazu, err, erwartet)
		}
	}
	if got := kollegium(t, s); got != "ALT= NEU= WEB=weber@schule.test" {
		t.Fatalf("nach dem Import: %s", got)
	}
	if faecher, _ := s.GetMeineFaecher(ctx, web.ID); len(faecher) != 1 || faecher[0].ID != "D" {
		t.Errorf("der Import ersetzt die Fächer: %+v", faecher)
	}
	neu, err := s.GetLehrkraftNachKuerzel(ctx, "NEU")
	pruefe(t, err)
	alt, err := s.GetLehrkraftNachKuerzel(ctx, "ALT")
	pruefe(t, err)
	zuteilen(t, s, "26/27", "5g1", "M", neu.ID)
	zuteilen(t, s, "26/27", "5g1", "D", alt.ID)
	zuteilen(t, s, "26/27", "5g2", "D", alt.ID)
	zuteilen(t, s, "26/27", "5g2", "D", web.ID)

	if l := eintragen(t, s, "neumann@schule.test", "NEU"); l.ID != neu.ID {
		t.Errorf("Neumann bekam eine zweite Zeile: %+v", l)
	}
	eintragen(t, s, "weber@schule.test", "ALT") // Weber heißt jetzt ALT und bekommt, was daran hing
	if got := kollegium(t, s); got != "ALT=weber@schule.test NEU=neumann@schule.test" {
		t.Fatalf("danach: %s", got)
	}
	zuteilungen, err := s.GetZuteilungen(ctx, "26/27")
	pruefe(t, err)
	got := ""
	for _, z := range zuteilungen {
		got += fmt.Sprintf("%s-%s ", z.UserKuerzel, z.SubjectID)
	}
	if got != "ALT-D NEU-M ALT-D " {
		t.Errorf("Zuteilungen: %s", got)
	}
}

// Die Liste wird zum Kollegium. Zwei dürfen dabei ihre Kürzel tauschen, und wer ohne Adresse
// dasteht, bleibt.
func TestLehrkraefteAbgleichen(t *testing.T) {
	s, ctx := NewTestStore(t), context.Background()
	for _, l := range [][2]string{{"a@schule.test", "AAA"}, {"b@schule.test", "BBB"}, {"c@schule.test", "CCC"}, {"d@schule.test", "DDD"}} {
		eintragen(t, s, l[0], l[1])
	}
	_, err := s.FaecherImportieren(ctx, []domain.Fachzuordnung{{Kuerzel: "OHNE", FachID: "M"}})
	pruefe(t, err)
	abgleich, err := s.LehrkraefteAbgleichen(ctx, []domain.Lehrkraft{
		{Email: "a@schule.test", Kuerzel: "BBB"}, {Email: "b@schule.test", Kuerzel: "AAA"},
		{Email: "c@schule.test", Kuerzel: "CCC"}, {Email: "e@schule.test", Kuerzel: "DDD"}})
	pruefe(t, err)
	if len(abgleich.Neu) != 1 || len(abgleich.Geaendert) != 2 || len(abgleich.Entfernt) != 1 || abgleich.Unveraendert != 1 {
		t.Errorf("Abgleich: %+v", abgleich)
	}
	if got := kollegium(t, s); got != "AAA=b@schule.test BBB=a@schule.test CCC=c@schule.test DDD=e@schule.test OHNE=" {
		t.Errorf("Kollegium: %s", got)
	}
}

func TestLoescheEntfernte(t *testing.T) {
	s, ctx := NewTestStore(t), context.Background()
	for i, tage := range []int{400, 300} {
		l := eintragen(t, s, fmt.Sprintf("%d@schule.test", i), fmt.Sprintf("L%d", i))
		_, err := s.db.Exec(`UPDATE users SET deleted_at = NOW() - make_interval(days => $2) WHERE id = $1`, l.ID, tage)
		pruefe(t, err)
	}
	eintragen(t, s, "da@schule.test", "DA")
	if n, err := s.LoescheEntfernte(ctx, 12); err != nil || n != 1 {
		t.Fatalf("gelöscht: %d %v, erwartet nur, wer länger als ein Jahr weg ist", n, err)
	}
	if rest := spalte(t, s.db, `SELECT kuerzel FROM users ORDER BY kuerzel`); strings.Join(rest, " ") != "DA L1" {
		t.Errorf("übrig: %v", rest)
	}
}

// Wer erst nach dem ersten Antrag ein Kürzel bekommt oder ein anderes, heißt auch in den alten
// Anträgen so; die der anderen bleiben, wie sie sind.
func TestSaveLehrkraft_KuerzelInDenAntraegen(t *testing.T) {
	s, ctx := NewTestStore(t), context.Background()
	antraege := map[string]int{}
	for _, email := range []string{"mueller@schule.test", "weber@schule.test"} {
		id, err := s.CreateTaskWithAttachments(ctx, domain.Task{
			Title: "Zoo", Category: "Sonstiges", RequestorEmail: email, TeacherCode: domain.KuerzelOderName("", email),
		}, nil, nil)
		pruefe(t, err)
		antraege[email] = id
	}
	for _, kuerzel := range []string{"MUE", "MÜL"} {
		eintragen(t, s, "mueller@schule.test", kuerzel)
		for email, will := range map[string]string{"mueller@schule.test": kuerzel, "weber@schule.test": "weber"} {
			antrag, err := s.GetTaskByID(ctx, antraege[email])
			pruefe(t, err)
			if antrag.TeacherCode != will {
				t.Errorf("Antrag von %s: %q, erwartet %q", email, antrag.TeacherCode, will)
			}
		}
	}
}
