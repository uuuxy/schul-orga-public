package store

import (
	"context"
	"testing"
	"time"

	"schul-orga/backend/internal/domain"
)

func TestMailqueue(t *testing.T) {
	s, ctx := NewTestStore(t), context.Background()
	for _, betreff := range []string{"eins", "zwei"} {
		if err := s.MailEinreihen(ctx, domain.Mail{An: "a@schule.test", Betreff: betreff, HTML: "<p>x</p>", Text: "x"}); err != nil {
			t.Fatal(err)
		}
	}
	naechste := func(want string) *domain.Mail {
		t.Helper()
		m, err := s.NaechsteMail(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if (m == nil) != (want == "") || m != nil && m.Betreff != want {
			t.Fatalf("nächste Mail %+v, erwartet %q", m, want)
		}
		return m
	}
	sql := func(befehl string, werte ...any) {
		t.Helper()
		if _, err := s.db.ExecContext(ctx, befehl, werte...); err != nil {
			t.Fatal(err)
		}
	}
	muss := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}

	// Jede geht genau einmal hinaus, älteste zuerst.
	eins, zwei := naechste("eins"), naechste("zwei")
	if eins.HTML != "<p>x</p>" || eins.Text != "x" || eins.TaskID != nil {
		t.Errorf("Mail: %+v", eins)
	}
	naechste("")
	muss(s.MailVerschickt(ctx, eins.ID))

	// Der Server ist mitten im Versand ausgegangen: Nach zehn Minuten ist sie wieder dran.
	sql(`UPDATE mail_queue SET next_attempt_at = NOW() - INTERVAL '1 second' WHERE id = $1`, zwei.ID)
	naechste("zwei")

	// Gescheitert: erst nach der Pause wieder, endgültig gar nicht mehr.
	spaeter, frueher := time.Now().Add(time.Hour), time.Now().Add(-time.Second)
	muss(s.MailGescheitert(ctx, zwei.ID, "aus", &spaeter))
	naechste("")
	muss(s.MailsWiederFaellig(ctx)) // nach einem Neustart sofort
	naechste("zwei")
	muss(s.MailGescheitert(ctx, zwei.ID, "aus", &frueher))
	if m := naechste("zwei"); m.Versuche != 2 || time.Since(m.Erstellt) > time.Minute || m.Erstellt.IsZero() {
		t.Errorf("%d Versuche, erstellt %s", m.Versuche, m.Erstellt)
	}
	muss(s.MailsWiederFaellig(ctx)) // was gerade verschickt wird, bleibt reserviert
	naechste("")
	muss(s.MailGescheitert(ctx, zwei.ID, "Adresse unbekannt", nil))
	naechste("")

	// Verschicktes ist nach einem Tag leer und nach 30 Tagen weg, Gescheitertes nach 90.
	stand := func(want string) {
		t.Helper()
		if _, err := s.MailsAufraeumen(ctx); err != nil {
			t.Fatal(err)
		}
		var ist string
		muss(s.db.QueryRowContext(ctx, `SELECT COALESCE(string_agg(subject || ':' || body, ' ' ORDER BY id), '') FROM mail_queue`).Scan(&ist))
		if ist != want {
			t.Errorf("Warteschlange %q, erwartet %q", ist, want)
		}
	}
	stand("eins:<p>x</p> zwei:<p>x</p>")
	sql(`UPDATE mail_queue SET updated_at = NOW() - INTERVAL '2 days'`)
	stand("eins: zwei:<p>x</p>")
	sql(`UPDATE mail_queue SET updated_at = NOW() - INTERVAL '31 days'`)
	stand("zwei:<p>x</p>")
	sql(`UPDATE mail_queue SET updated_at = NOW() - INTERVAL '91 days'`)
	stand("")
}

// Gestaut ist der Versand, wenn seit einer halben Stunde nichts mehr hinausgeht, auch mitten in einer
// Aussendung. Klemmt es nur bei einer Adresse, kommen die anderen Mails durch.
func TestMailstau(t *testing.T) {
	s, ctx := NewTestStore(t), context.Background()
	const offen, weg, aufgegeben = "FAILED", "SENT", "FAILED_PERMANENT"
	type mail struct {
		status            string
		versuche          int
		erstellt, zuletzt int // vor so vielen Minuten
	}
	for _, f := range []struct {
		name     string
		mails    []mail
		erwartet int
	}{
		{"nichts zu tun", nil, 0},
		{"alles verschickt", []mail{{weg, 0, 60, 60}}, 0},
		{"eben erst gescheitert", []mail{{weg, 0, 60, 60}, {offen, 3, 20, 5}}, 0},
		{"nichts geht mehr", []mail{{weg, 0, 90, 90}, {offen, 5, 60, 5}, {"PENDING", 0, 40, 40}, {offen, 1, 10, 9}}, 2},
		{"noch nie ging etwas", []mail{{offen, 5, 60, 5}}, 1},
		{"mitten in einer Aussendung ist Schluss", []mail{{weg, 0, 60, 59}, {offen, 5, 60, 5}, {offen, 5, 60, 4}}, 2},
		{"nur eine Adresse klemmt", []mail{{offen, 5, 60, 10}, {weg, 0, 5, 4}}, 0},
		{"die Adresse gibt es nicht", []mail{{weg, 0, 90, 90}, {aufgegeben, 1, 60, 60}}, 0},
		{"nach vier Tagen aufgegeben", []mail{{weg, 0, 9000, 9000}, {aufgegeben, 24, 8000, 2000}}, 1},
		{"aufgegeben, danach ging es wieder", []mail{{aufgegeben, 24, 8000, 2000}, {weg, 0, 100, 100}}, 0},
	} {
		if _, err := s.db.ExecContext(ctx, `DELETE FROM mail_queue`); err != nil {
			t.Fatal(err)
		}
		for _, m := range f.mails {
			if _, err := s.db.ExecContext(ctx, `
				INSERT INTO mail_queue (recipient, subject, body, text, status, retries, created_at, updated_at)
				VALUES ('a@schule.test', 'x', 'x', 'x', $1, $2, NOW() - make_interval(mins => $3), NOW() - make_interval(mins => $4))`,
				m.status, m.versuche, m.erstellt, m.zuletzt); err != nil {
				t.Fatal(err)
			}
		}
		stau, err := s.Mailstau(ctx)
		if err != nil || stau.Anzahl != f.erwartet || (stau.Seit != nil) != (f.erwartet > 0) {
			t.Errorf("%s: %+v, %v, erwartet %d", f.name, stau, err, f.erwartet)
		}
	}
}
