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
	muss(s.MailGescheitert(ctx, zwei.ID, "aus", &frueher))
	if m := naechste("zwei"); m.Versuche != 2 {
		t.Errorf("Versuche: %d", m.Versuche)
	}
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
