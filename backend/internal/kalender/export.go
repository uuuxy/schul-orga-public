// Package kalender schickt die neu genehmigten Schultermine einmal in der Woche an die Stelle
// „Kalender-Verwaltung“ (Einstellungen → Abteilungen, Person und Vertretung), als iCalendar-Datei
// und als CSV für LANIS. Jeder Termin geht genau einmal hinaus, nach einer neuen Genehmigung noch
// einmal. Wird ein Termin danach doch abgelehnt oder wieder geöffnet, nennt ihn die nächste Mail
// als abgesagt. Ob und wann sie geht, steht in der Umgebung (CALENDAR_EXPORT_…).
package kalender

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"schul-orga/backend/internal/config"
	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/mail"
)

type speicher interface {
	SchultermineFuerExport(ctx context.Context) ([]domain.Task, error)
	MerkeExport(ctx context.Context, ids []int) error
	GetDepartmentByID(ctx context.Context, id string) (*domain.Department, error)
}

type versand interface {
	Verschicken(m domain.Mail, anhaenge ...mail.Anhang) error
}

// Export ist der wöchentliche Versand.
type Export struct {
	speicher speicher
	versand  versand
	cfg      config.FeaturesConfig
}

func NeuerExport(s speicher, v versand, cfg config.FeaturesConfig) *Export {
	return &Export{speicher: s, versand: v, cfg: cfg}
}

// Starten plant den Versand, bis ctx endet. Ausgeschaltet tut es nichts.
func (e *Export) Starten(ctx context.Context) {
	if !e.cfg.CalendarExportEnabled {
		slog.Info("Kalender-Export: ausgeschaltet")
		return
	}
	naechster := naechsterLauf(time.Now(), e.cfg.CalendarExportDay, e.cfg.CalendarExportTime)
	for {
		slog.Info("Kalender-Export: geplant", "am", naechster.Format("02.01.2006 15:04"))
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Until(naechster)):
			naechster = e.lauf(ctx, time.Now())
		}
	}
}

// lauf verschickt und sagt, wann es weitergeht: nächste Woche, nach einem Fehler in einer Stunde.
func (e *Export) lauf(ctx context.Context, jetzt time.Time) time.Time {
	if err := e.verschicken(ctx); err != nil {
		slog.Error("Kalender-Export: nicht verschickt, nächster Versuch in einer Stunde", "error", err)
		return jetzt.Add(time.Hour)
	}
	return naechsterLauf(jetzt, e.cfg.CalendarExportDay, e.cfg.CalendarExportTime)
}

// verschicken schickt, was der Schulkalender noch nicht weiß. Gemerkt wird es erst, wenn die Mail
// hinaus ist, an die Person oder ihre Vertretung.
func (e *Export) verschicken(ctx context.Context) error {
	stelle, err := e.speicher.GetDepartmentByID(ctx, domain.StelleKalender)
	if err != nil {
		return err
	}
	if stelle == nil || len(stelle.Adressen()) == 0 {
		return errors.New("die Stelle „Kalender-Verwaltung“ hat keine Person (Einstellungen → Abteilungen)")
	}
	antraege, err := e.speicher.SchultermineFuerExport(ctx)
	if err != nil {
		return err
	}
	if len(antraege) == 0 {
		slog.Info("Kalender-Export: nichts Neues")
		return nil
	}
	neu, abgesagt := aufteilen(antraege)
	jetzt := time.Now()
	_, kw := jetzt.ISOWeek()
	var anhaenge []mail.Anhang
	if len(neu) > 0 {
		anhaenge = []mail.Anhang{
			{Name: fmt.Sprintf("schultermine_kw%d.ics", kw), Typ: "text/calendar", Inhalt: ics(neu, jetzt)},
			{Name: fmt.Sprintf("schultermine_kw%d.csv", kw), Typ: "text/csv; charset=utf-8", Inhalt: lanisCSV(neu)},
		}
	}
	nachricht := domain.Mail{Betreff: fmt.Sprintf("Schultermine, Kalenderwoche %d", kw), Text: text(neu, abgesagt)}
	if err := e.anStelle(stelle.Adressen(), nachricht, anhaenge); err != nil {
		return err
	}
	ids := make([]int, len(antraege))
	for i, a := range antraege {
		ids[i] = a.ID
	}
	slog.Info("Kalender-Export: verschickt", "neu", len(neu), "abgesagt", len(abgesagt))
	if err := e.speicher.MerkeExport(ctx, ids); err != nil {
		slog.Error("Kalender-Export: verschickt, aber nicht gemerkt, nächste Woche kommt alles noch einmal", "error", err)
	}
	return nil
}

// anStelle scheitert nur, wenn niemand die Mail bekam. Hat eine der beiden sie, stünde beim nächsten
// Versuch alles doppelt im Schulkalender.
func (e *Export) anStelle(adressen []string, m domain.Mail, anhaenge []mail.Anhang) error {
	var fehler []error
	for _, m.An = range adressen {
		if err := e.versand.Verschicken(m, anhaenge...); err != nil {
			fehler = append(fehler, fmt.Errorf("an %s: %w", m.An, err))
		}
	}
	if len(fehler) == len(adressen) {
		return errors.Join(fehler...)
	}
	if len(fehler) > 0 {
		slog.Error("Kalender-Export: nur an eine von zwei Adressen verschickt", "error", errors.Join(fehler...))
	}
	return nil
}

// aufteilen trennt die genehmigten Termine von denen, die nicht mehr stattfinden.
func aufteilen(antraege []domain.Task) (neu, abgesagt []termin) {
	for _, a := range antraege {
		if a.Status == domain.StatusApproved {
			neu = append(neu, terminAus(a))
		} else {
			abgesagt = append(abgesagt, terminAus(a))
		}
	}
	return neu, abgesagt
}

// text ist die Mail: was im Anhang steckt und was aus dem Schulkalender heraus muss.
func text(neu, abgesagt []termin) string {
	var b strings.Builder
	b.WriteString("Guten Morgen,\n\n")
	if len(neu) > 0 {
		b.WriteString("diese Schultermine sind neu genehmigt:\n\n" + liste(neu) + `
Im Anhang stehen sie zweimal: schultermine.ics für Kalender wie Outlook, Google
oder Apple, schultermine.csv für den Import in LANIS.

`)
	}
	if len(abgesagt) > 0 {
		b.WriteString("Diese Termine sind nicht mehr genehmigt. Bitte löschen Sie sie im Schulkalender:\n\n" + liste(abgesagt) + "\n")
	}
	b.WriteString(`Diese Mail kommt von selbst aus Schul-Orga. Wer sie bekommt, steht dort unter
Einstellungen → Abteilungen bei der Stelle „Kalender-Verwaltung“.
`)
	return b.String()
}

func liste(termine []termin) string {
	var b strings.Builder
	for _, t := range termine {
		fmt.Fprintf(&b, "- %s: %s (%s)\n", t.von.Format("02.01.2006"), t.antrag.Title, t.gruppe)
	}
	return b.String()
}

// naechsterLauf: der nächste Wochentag (englisch wie in time.Weekday, sonst Montag) um diese Uhrzeit
// (sonst 7 Uhr), nach jetzt.
func naechsterLauf(jetzt time.Time, tag, uhrzeit string) time.Time {
	uhr, err := time.Parse("15:04", uhrzeit)
	if err != nil {
		uhr = time.Date(0, 1, 1, 7, 0, 0, 0, time.UTC)
	}
	ziel := time.Monday
	for t := time.Sunday; t <= time.Saturday; t++ {
		if t.String() == tag {
			ziel = t
		}
	}
	lauf := time.Date(jetzt.Year(), jetzt.Month(), jetzt.Day(), uhr.Hour(), uhr.Minute(), 0, 0, jetzt.Location())
	lauf = lauf.AddDate(0, 0, (int(ziel)-int(jetzt.Weekday())+7)%7)
	if !lauf.After(jetzt) {
		lauf = lauf.AddDate(0, 0, 7)
	}
	return lauf
}
