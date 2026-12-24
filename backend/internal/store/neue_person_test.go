package store

import (
	"context"
	"fmt"
	"testing"

	"schul-orga/backend/internal/domain"
)

// Eine Stelle bekommt eine neue Person: Offene Anfragen gehen an sie, mit eigener Mail. Was beantwortet
// oder entschieden ist, bleibt bei der alten.
func TestNeuePersonEinerStelle(t *testing.T) {
	s := NewTestStore(t)
	ctx := context.Background()
	alsHausmeister := func(person, vertretung string) {
		t.Helper()
		pruefe(t, s.UpdateDepartment(ctx, domain.Department{ID: "role_hausmeister", Name: "Hausmeister",
			ManagerEmail: person, Vertretung: vertretung}, "sl@schule.test"))
	}
	einreichen := func(status domain.TaskStatus, link string) int {
		t.Helper()
		a := stelle("Hausmeister", status)
		a.Token = link
		return antragMitStellen(t, s, a)
	}
	siehtUnterFreigaben := func(adresse string, erwartet ...int) {
		t.Helper()
		freigaben, err := s.MeineFreigaben(ctx, adresse, 10)
		pruefe(t, err)
		ids := map[int]bool{}
		for _, f := range freigaben {
			ids[f.Antrag.ID] = true
		}
		soll := map[int]bool{}
		for _, id := range erwartet {
			soll[id] = true
		}
		if fmt.Sprint(ids) != fmt.Sprint(soll) {
			t.Errorf("%s sieht %v, erwartet %v", adresse, ids, soll)
		}
	}

	alsHausmeister("hausmeister@schule.test", "")
	offen := einreichen(domain.StatusPendingApproval, "offen")
	kenntnis := einreichen(domain.StatusNotified, "kenntnis")
	beantwortet := einreichen(domain.StatusPendingApproval, "beantwortet")
	pruefe(t, antwortZumLink(s, ctx, "beantwortet", domain.StatusApproved, ""))
	entschieden := einreichen(domain.StatusPendingApproval, "entschieden")
	_, err := s.db.ExecContext(ctx, "UPDATE tasks SET status = 'Approved' WHERE id = $1", entschieden)
	pruefe(t, err)

	alsHausmeister("neu@schule.test", "")
	siehtUnterFreigaben("neu@schule.test", offen, kenntnis)
	siehtUnterFreigaben("hausmeister@schule.test", beantwortet, entschieden)
	erwarteStand(t, s, offen, domain.StatusPendingApproval, "nach dem Wechsel")
	if _, err := s.GetApprovalByToken(ctx, "offen"); err == nil {
		t.Error("Der Link der früheren Person gilt noch")
	}

	// Noch einmal speichern oder eine Vertretung eintragen: keine zweite Anfrage.
	alsHausmeister("NEU@schule.test", "vertretung@schule.test")
	siehtUnterFreigaben("vertretung@schule.test", offen, kenntnis)
	for id, erwartet := range map[int]string{
		offen:    "eingereicht (lehrkraft@schule.test) | angefragt Hausmeister | angefragt Hausmeister (sl@schule.test)",
		kenntnis: "eingereicht (lehrkraft@schule.test) | informiert Hausmeister | informiert Hausmeister (sl@schule.test)",
	} {
		if got := verlaufAls(verlaufVon(t, s, id)); got != erwartet {
			t.Errorf("Verlauf: %s", got)
		}
	}

	// Ohne Adresse bleibt die Anfrage bei der bisherigen Person.
	alsHausmeister("", "")
	siehtUnterFreigaben("neu@schule.test", offen, kenntnis)
}

// Nimmt der Mailserver die Adresse einer Stelle nicht an, steht das am Antrag, bis eine neue Mail
// unterwegs ist.
func TestMailAnStelleAbgelehnt(t *testing.T) {
	s := NewTestStore(t)
	ctx := context.Background()
	id := antragMitStellen(t, s, stelle("Hausmeister", domain.StatusPendingApproval), stelle("Technik", domain.StatusPendingApproval))
	abgelehnt := func(erwartet string) {
		t.Helper()
		approvals, err := s.GetTaskApprovals(ctx, id)
		pruefe(t, err)
		got := ""
		for _, a := range approvals {
			got += fmt.Sprintf("%s:%t ", a.Role, a.MailAbgelehnt)
		}
		if got != erwartet {
			t.Errorf("abgelehnt: %q, erwartet %q", got, erwartet)
		}
	}
	verschicken := func(an string) int {
		t.Helper()
		pruefe(t, s.MailEinreihen(ctx, domain.Mail{An: an, Betreff: "Anfrage", HTML: "x", Text: "x", TaskID: &id}))
		m, err := s.NaechsteMail(ctx)
		pruefe(t, err)
		return m.ID
	}
	abgelehnt("Hausmeister:false Technik:false ")
	pruefe(t, s.MailVerschickt(ctx, verschicken("technik@schule.test")))
	pruefe(t, s.MailGescheitert(ctx, verschicken("Hausmeister@schule.test"), "550 unbekannt", nil))
	abgelehnt("Hausmeister:true Technik:false ")
	verschicken("hausmeister@schule.test")
	abgelehnt("Hausmeister:false Technik:false ")
}
