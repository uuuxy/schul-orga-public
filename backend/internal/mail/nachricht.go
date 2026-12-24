// Package mail baut die Mails und verschickt sie. Alle sehen gleich aus (vorlage.html, vorlage.txt):
// eine Überschrift, ein Satz, dazu Begründung oder Kommentar, der Antrag in Stichworten und ein
// Knopf. Handler reihen sie ein (Warteschlange), hinaus schickt sie der Mailer
// (worker/mail_worker.go), damit keine verloren geht.
package mail

import (
	"bytes"
	"context"
	_ "embed"
	"fmt"
	htmlvorlage "html/template"
	"strings"
	textvorlage "text/template"

	"schul-orga/backend/internal/domain"
)

// Nachricht ist, was in einer Mail steht. Was leer ist, fehlt darin.
type Nachricht struct {
	TaskID  int // der Antrag, zu dem sie gehört; 0, wenn zu keinem (Abfrage der Einsatzwünsche)
	Betreff string
	Kopf    string // die Überschrift, etwa „Genehmigt“
	Satz    string // was geschehen und was zu tun ist
	Zitat   string // Begründung, Anmerkung oder Kommentar, wie jemand sie geschrieben hat
	Angaben []Angabe
	Knopf   string
	Link    string // wohin der Knopf führt
	Hinweis string // klein darunter
}

// Angabe ist eine Zeile über den Antrag, etwa „Termin: Mi, 13.01.2027“.
type Angabe struct{ Name, Wert string }

// Notifier nimmt eine Mail an und kümmert sich um den Versand.
type Notifier interface {
	Senden(an string, n Nachricht) error
}

var (
	//go:embed vorlage.html
	htmlQuelle string
	//go:embed vorlage.txt
	textQuelle string

	alsHTML = htmlvorlage.Must(htmlvorlage.New("html").Funcs(htmlvorlage.FuncMap{"zeilen": zeilen}).Parse(htmlQuelle))
	alsText = textvorlage.Must(textvorlage.New("text").Parse(textQuelle))
)

// zeilen: Outlook kennt kein white-space, jeder Umbruch wird ein <br>.
func zeilen(text string) []string { return strings.Split(text, "\n") }

type warteschlange interface {
	MailEinreihen(ctx context.Context, m domain.Mail) error
}

// Warteschlange legt Mails in die Datenbank; verschickt werden sie im Hintergrund.
type Warteschlange struct {
	speicher warteschlange
	appURL   string // dort liegt das Logo
}

func NeueWarteschlange(s warteschlange, appURL string) *Warteschlange {
	return &Warteschlange{speicher: s, appURL: strings.TrimRight(appURL, "/")}
}

// Senden reiht die Nachricht ein.
func (w *Warteschlange) Senden(an string, n Nachricht) error {
	m, err := w.gesetzt(an, n)
	if err != nil {
		return fmt.Errorf("Mail %q: %w", n.Betreff, err)
	}
	return w.speicher.MailEinreihen(context.Background(), m)
}

// gesetzt füllt die Vorlagen.
func (w *Warteschlange) gesetzt(an string, n Nachricht) (domain.Mail, error) {
	var html, text bytes.Buffer
	inhalt := struct {
		Nachricht
		AppURL string
	}{n, w.appURL}
	if err := alsHTML.Execute(&html, inhalt); err != nil {
		return domain.Mail{}, err
	}
	if err := alsText.Execute(&text, inhalt); err != nil {
		return domain.Mail{}, err
	}
	m := domain.Mail{An: an, Betreff: n.Betreff, HTML: html.String(), Text: text.String()}
	if n.TaskID != 0 {
		m.TaskID = &n.TaskID
	}
	return m, nil
}
