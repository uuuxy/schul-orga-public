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
func (a *attrappe) Verschicken(m domain.Mail, _ ...mail.Anhang) error {
	return a.fehler[m.An]
}

// Alles, was fällig ist, geht in einem Durchgang hinaus; eine gescheiterte Mail hält die übrigen
// nicht auf.
func TestLeeren(t *testing.T) {
	a := &attrappe{
		mails:  []domain.Mail{{ID: 1, An: "a"}, {ID: 2, An: "weg"}, {ID: 3, An: "b"}, {ID: 4, An: "tippfehler"}, {ID: 5, An: "weg", Versuche: 11}},
		fehler: map[string]error{"weg": errors.New("aus"), "tippfehler": mail.ErrAdresse},
	}
	NewMailWorker(a, a).leeren(context.Background())
	want := []string{"1 verschickt", "2 aus, noch einmal: true", "3 verschickt",
		"4 " + mail.ErrAdresse.Error() + ", noch einmal: false", "5 aus, noch einmal: false"}
	if !slices.Equal(a.stand, want) {
		t.Errorf("Stand %q, erwartet %q", a.stand, want)
	}
}

func TestNaechsterVersuch(t *testing.T) {
	jetzt := time.Now()
	var gesamt time.Duration
	for gescheitert := range 11 {
		pause := naechsterVersuch(gescheitert, errors.New("aus"), jetzt).Sub(jetzt)
		if pause > 6*time.Hour {
			t.Errorf("Pause nach %d Versuchen: %s", gescheitert+1, pause)
		}
		gesamt += pause
	}
	if gesamt < 20*time.Hour {
		t.Errorf("Nach %s ist Schluss, ein Ausfall über Nacht soll nichts kosten", gesamt)
	}
}
