package worker

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/mail"
)

type attrappe struct {
	mails  []domain.Mail
	stand  []string
	fehler map[string]error
}

func (a *attrappe) NaechsteMail(context.Context) (*domain.Mail, error) {
	if len(a.mails) == 0 {
		return nil, nil
	}
	m := a.mails[0]
	a.mails = a.mails[1:]
	return &m, nil
}
func (a *attrappe) MailVerschickt(_ context.Context, id int) error {
	a.stand = append(a.stand, fmt.Sprintf("%d verschickt", id))
	return nil
}
func (a *attrappe) MailGescheitert(_ context.Context, id int, grund string, wieder *time.Time) error {
	a.stand = append(a.stand, fmt.Sprintf("%d %s, noch einmal: %t", id, grund, wieder != nil))
	return nil
}
func (a *attrappe) MailsAufraeumen(context.Context) (int64, error) { return 0, nil }
func (a *attrappe) MailsWiederFaellig(context.Context) error       { return nil }
func (a *attrappe) Verschicken(m domain.Mail, _ ...mail.Anhang) error {
	return a.fehler[m.An]
}

// Alles, was fällig ist, geht in einem Durchgang hinaus; eine gescheiterte Mail hält die übrigen
// nicht auf.
func TestLeeren(t *testing.T) {
	a := &attrappe{
		mails: []domain.Mail{{ID: 1, An: "a"}, {ID: 2, An: "weg", Erstellt: time.Now()}, {ID: 3, An: "b"}, {ID: 4, An: "tippfehler", Erstellt: time.Now()},
			{ID: 5, An: "weg", Erstellt: time.Now().Add(-domain.MailFrist)}},
		fehler: map[string]error{"weg": errors.New("aus"), "tippfehler": mail.ErrAdresse},
	}
	NewMailWorker(a, a).leeren(context.Background())
	want := []string{"1 verschickt", "2 aus, noch einmal: true", "3 verschickt",
		"4 " + mail.ErrAdresse.Error() + ", noch einmal: false", "5 aus, noch einmal: false"}
	if !slices.Equal(a.stand, want) {
		t.Errorf("Stand %q, erwartet %q", a.stand, want)
	}
}

// Fällt das Versandkonto von Freitagmittag bis Montag aus, geht danach alles hinaus. Nach vier Tagen ist
// Schluss, und nie wartet eine Mail länger als sechs Stunden.
func TestNaechsterVersuch(t *testing.T) {
	aus, erstellt := errors.New("aus"), time.Now()
	jetzt, m := erstellt, domain.Mail{Erstellt: erstellt}
	for {
		wieder := naechsterVersuch(m, aus, jetzt)
		if wieder == nil {
			break
		}
		if pause := wieder.Sub(jetzt); pause < time.Minute || pause > 6*time.Hour {
			t.Fatalf("Pause nach %d Versuchen: %s", m.Versuche+1, pause)
		}
		jetzt = *wieder
		m.Versuche++
	}
	if gesamt := jetzt.Sub(erstellt); gesamt < 72*time.Hour || gesamt > 5*24*time.Hour {
		t.Errorf("nach %s und %d Versuchen ist Schluss", gesamt, m.Versuche)
	}
	if naechsterVersuch(domain.Mail{Erstellt: erstellt, Versuche: 500}, aus, erstellt) == nil {
		t.Error("viele Neustarts dürfen keine Mail kosten")
	}
	if naechsterVersuch(domain.Mail{Erstellt: erstellt}, mail.ErrAdresse, erstellt) != nil {
		t.Error("eine Adresse, die es nicht gibt, gibt es auch später nicht")
	}
}
