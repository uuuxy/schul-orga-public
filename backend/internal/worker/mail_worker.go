// mail_worker.go – Verschickt im Hintergrund, was in der Warteschlange der E-Mails liegt.
package worker

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/mail"
)

type speicher interface {
	MailsWiederFaellig(ctx context.Context) error
	NaechsteMail(ctx context.Context) (*domain.Mail, error)
	MailVerschickt(ctx context.Context, id int) error
	MailGescheitert(ctx context.Context, id int, grund string, wieder *time.Time) error
	MailsAufraeumen(ctx context.Context) (int64, error)
}

type versand interface {
	Verschicken(m domain.Mail, anhaenge ...mail.Anhang) error
}

// MailWorker holt die Mails einzeln aus der Warteschlange.
type MailWorker struct {
	speicher speicher
	versand  versand
}

func NewMailWorker(s speicher, v versand) *MailWorker {
	return &MailWorker{speicher: s, versand: v}
}

// Start verschickt alle dreißig Sekunden, was ansteht, und räumt einmal am Tag auf, bis ctx endet. Nach
// einem Neustart ist auch dran, was sonst noch Stunden wartete: Oft hat gerade jemand das
// Versandkonto in Ordnung gebracht.
func (w *MailWorker) Start(ctx context.Context) {
	if err := w.speicher.MailsWiederFaellig(ctx); err != nil {
		slog.Error("[MAIL] Gescheiterte warten auf ihren nächsten Versuch", "error", err)
	}
	takt, taeglich := time.NewTicker(30*time.Second), time.NewTicker(24*time.Hour)
	defer takt.Stop()
	defer taeglich.Stop()
	w.leeren(ctx)
	w.aufraeumen(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-takt.C:
			w.leeren(ctx)
		case <-taeglich.C:
			w.aufraeumen(ctx)
		}
	}
}

// leeren verschickt eine Mail nach der anderen, bis keine mehr fällig ist.
func (w *MailWorker) leeren(ctx context.Context) {
	for ctx.Err() == nil {
		m, err := w.speicher.NaechsteMail(ctx)
		if err != nil {
			slog.Error("[MAIL] Warteschlange nicht lesbar", "error", err)
			return
		}
		if m == nil {
			return
		}
		w.verschicken(ctx, *m)
	}
}

func (w *MailWorker) verschicken(ctx context.Context, m domain.Mail) {
	err := w.versand.Verschicken(m)
	if err == nil {
		slog.Info("[MAIL] Verschickt", "id", m.ID, "an", m.An)
		if err := w.speicher.MailVerschickt(ctx, m.ID); err != nil {
			slog.Error("[MAIL] Verschickt, aber nicht abgehakt", "id", m.ID, "error", err)
		}
		return
	}
	wieder := naechsterVersuch(m, err, time.Now())
	if wieder == nil {
		slog.Error("[MAIL] Endgültig nicht verschickt", "id", m.ID, "an", m.An, "betreff", m.Betreff, "error", err)
	} else {
		slog.Warn("[MAIL] Nicht verschickt, neuer Versuch folgt", "id", m.ID, "um", wieder.Format("02.01. 15:04"), "error", err)
	}
	if err := w.speicher.MailGescheitert(ctx, m.ID, err.Error(), wieder); err != nil {
		slog.Error("[MAIL] Fehlschlag nicht gemerkt", "id", m.ID, "error", err)
	}
}

// naechsterVersuch: nach einer Minute, dann immer doppelt so lange, höchstens sechs Stunden. Nach
// domain.MailFrist ist Schluss, bei einer Adresse, die es nicht gibt, sofort.
func naechsterVersuch(m domain.Mail, err error, jetzt time.Time) *time.Time {
	if errors.Is(err, mail.ErrAdresse) || jetzt.Sub(m.Erstellt) >= domain.MailFrist {
		return nil
	}
	wieder := jetzt.Add(min(time.Minute<<min(m.Versuche, 9), 6*time.Hour))
	return &wieder
}

func (w *MailWorker) aufraeumen(ctx context.Context) {
	if n, err := w.speicher.MailsAufraeumen(ctx); err != nil {
		slog.Error("[MAIL] Aufräumen gescheitert", "error", err)
	} else if n > 0 {
		slog.Info("[MAIL] Alte Einträge gelöscht", "anzahl", n)
	}
}
