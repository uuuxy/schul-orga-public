// meldung_mail.go – Die Mail zu einer Meldung (melder.go): Überschrift und Satz je Ereignis,
// darunter der Antrag in Stichworten und ein Knopf. Status-Link und Anfrage-Link entstehen hier,
// mit ihrer Mail; an der Beteiligung steht nur ihr Hash.
package tasks

import (
	"context"
	"crypto/rand"
	"fmt"
	"slices"
	"strings"

	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/mail"
)

// mailtext: Überschrift und Satz je Ereignis.
type mailtext struct {
	kopf      string
	lehrkraft string // an die Lehrkraft
	stelle    string // an eine Stelle
	zustimmen string // dazu an eine Stelle, die zustimmen muss
}

var mailtexte = map[domain.EreignisArt]mailtext{
	domain.EreignisEingereicht:     {kopf: "Eingegangen", lehrkraft: "Ihr Antrag ist eingegangen. Sie bekommen eine E-Mail, sobald die Schulleitung entschieden hat."},
	domain.EreignisAngefragt:       {kopf: "Ihre Zustimmung ist gefragt", stelle: "Bitte sehen Sie sich den Antrag an. Stimmen Sie zu oder schreiben Sie, was dagegen spricht. Danach entscheidet die Schulleitung."},
	domain.EreignisInformiert:      {kopf: "Zur Kenntnis", stelle: "Sie bekommen diesen Antrag zur Kenntnis. Eine Antwort ist nicht nötig."},
	domain.EreignisGeaendert:       {kopf: "Geändert"}, // den Satz baut aenderung
	domain.EreignisGenehmigt:       {kopf: "Genehmigt", lehrkraft: "Die Schulleitung hat Ihren Antrag genehmigt.", stelle: "Die Schulleitung hat den Antrag genehmigt."},
	domain.EreignisAbgelehnt:       {kopf: "Abgelehnt", lehrkraft: "Die Schulleitung hat Ihren Antrag abgelehnt.", stelle: "Die Schulleitung hat den Antrag abgelehnt."},
	domain.EreignisWiederGeoeffnet: {kopf: "Wieder offen", lehrkraft: "Die Schulleitung hat Ihren Antrag wieder geöffnet, er wird neu entschieden.", stelle: "Die Schulleitung hat den Antrag wieder geöffnet, er wird neu entschieden.", zustimmen: "Bis dahin können Sie Ihre Antwort geben oder ändern."},
	domain.EreignisZurueckgezogen:  {kopf: "Zurückgezogen", stelle: "Die Lehrkraft hat den Antrag zurückgezogen.", zustimmen: "Ihre Antwort ist nicht mehr nötig."},
	domain.EreignisKommentar:       {kopf: "Neuer Kommentar"}, // den Satz baut kommentarVon
}

// mailZu verschickt die Mail einer Meldung; links hält die Anfrage-Links je Beteiligung für die
// übrigen Mails desselben Ereignisses.
func (h *Handler) mailZu(ctx context.Context, e domain.Ereignis, t *domain.Task, m domain.Meldung, links map[int]string) error {
	kopf := mailtexte[e.Art].kopf
	n := mail.Nachricht{
		TaskID: t.ID, Betreff: kopf + ": " + t.Title, Kopf: kopf,
		Satz: satzZu(e, t, m), Zitat: e.Text, Angaben: angaben(t, m),
		Knopf: "Antrag ansehen", Link: h.seite(t, m),
	}
	if e.Art == domain.EreignisGeaendert {
		n.Zitat = "" // was sich geändert hat, steht im Satz
	}
	if m.Als != domain.AlsLehrkraft {
		n.Hinweis = fmt.Sprintf("Sie bekommen diese E-Mail für die Stelle „%s“.", m.Stelle.Role)
	}
	var err error
	switch e.Art {
	case domain.EreignisEingereicht:
		n.Link, err = h.statusLink(ctx, t)
	case domain.EreignisAngefragt:
		n.Knopf = "Ansehen und antworten"
		n.Link, err = h.anfrageLink(ctx, m.Stelle, links)
	}
	if err != nil {
		return err
	}
	return h.notifier.Senden(m.An, n)
}

// satzZu: was geschehen ist, und bei einer Stelle, die zustimmen muss, was das für sie heißt.
func satzZu(e domain.Ereignis, t *domain.Task, m domain.Meldung) string {
	text := mailtexte[e.Art]
	switch {
	case e.Art == domain.EreignisGeaendert:
		return aenderung(e, t, m)
	case e.Art == domain.EreignisKommentar:
		return kommentarVon(e, t)
	case m.Als == domain.AlsLehrkraft:
		return text.lehrkraft
	case m.Stelle.MussZustimmen():
		return strings.TrimSpace(text.stelle + " " + text.zustimmen)
	}
	return text.stelle
}

// angaben: der Antrag in Stichworten.
func angaben(t *domain.Task, m domain.Meldung) []mail.Angabe {
	alle := []mail.Angabe{{Name: "Antrag", Wert: t.Title}, {Name: "Art", Wert: t.Category}, {Name: "Termin", Wert: termin(t)}, {Name: "Klasse", Wert: domain.KlassenText(t.Class)}}
	if m.Als != domain.AlsLehrkraft {
		alle = append(alle, mail.Angabe{Name: "Lehrkraft", Wert: t.TeacherCode})
	}
	return slices.DeleteFunc(alle, func(a mail.Angabe) bool { return a.Wert == "" })
}

var wochentage = [...]string{"So", "Mo", "Di", "Mi", "Do", "Fr", "Sa"}

func termin(t *domain.Task) string {
	if t.DueDate == nil {
		return ""
	}
	return wochentage[t.DueDate.Weekday()] + ", " + t.DueDate.Format("02.01.2006")
}

// statusLink: Mit ihrer Bestätigung bekommt die Lehrkraft den Link zum Stand, ohne Anmeldung.
func (h *Handler) statusLink(ctx context.Context, t *domain.Task) (string, error) {
	token := rand.Text()
	return h.config.Server.Seite("/status/" + token), h.store.StatusLinkSetzen(ctx, t.ID, token)
}

// anfrageLink: Mit ihrer Anfrage bekommt die Stelle den Link zum Antworten, Person und Vertretung
// denselben.
func (h *Handler) anfrageLink(ctx context.Context, b domain.TaskApproval, links map[int]string) (string, error) {
	token, da := links[b.ID]
	if !da {
		token = rand.Text()
		if err := h.store.AnfrageLinkSetzen(ctx, b.ID, token); err != nil {
			return "", err
		}
		links[b.ID] = token
	}
	return h.config.Server.Seite("/approval/" + token), nil
}

// kommentarVon: Der Kommentar selbst steht darunter.
func kommentarVon(e domain.Ereignis, t *domain.Task) string {
	switch von := domain.VonWem(e.Wer, t.RequestorEmail); {
	case e.Stelle != "":
		return "Neuer Kommentar von der Stelle „" + e.Stelle + "“:"
	case von != "":
		return "Neuer Kommentar von der " + von + ":"
	}
	return "Neuer Kommentar zum Antrag:"
}

// aenderung: wer was geändert hat; wer zustimmen muss, liest dazu, ob seine Antwort noch aussteht
// oder ob er sie ändern will.
func aenderung(e domain.Ereignis, t *domain.Task, m domain.Meldung) string {
	var satz string
	switch von := domain.VonWem(e.Wer, t.RequestorEmail); {
	case m.Als == domain.AlsLehrkraft:
		satz = "Die Schulleitung hat Ihren Antrag geändert"
	case von == "":
		satz = "Der Antrag wurde geändert"
	default:
		satz = "Die " + von + " hat den Antrag geändert"
	}
	satz += ": " + e.Text + "."
	switch {
	case m.Als == domain.AlsLehrkraft || !m.Stelle.MussZustimmen():
		return satz
	case m.Stelle.Status == domain.StatusPendingApproval:
		return satz + " Ihre Antwort steht noch aus."
	}
	return satz + " Passt Ihre Antwort noch? Ändern können Sie sie bis zur Entscheidung."
}

// seite: wo jemand den Antrag findet, die Lehrkraft unter „Meine Anträge“, eine Stelle unter
// „Meine Freigaben“ (angemeldet mit dem Schulkonto).
func (h *Handler) seite(t *domain.Task, m domain.Meldung) string {
	pfad := "/meine-freigaben"
	if m.Als == domain.AlsLehrkraft {
		pfad = "/meine-antraege"
	}
	return h.config.Server.Seite(fmt.Sprintf("%s?antrag=%d", pfad, t.ID))
}
