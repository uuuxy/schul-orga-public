package mail

import (
	"context"
	"strings"
	"testing"

	"schul-orga/backend/internal/domain"
)

type speicherattrappe struct{ mails []domain.Mail }

func (s *speicherattrappe) MailEinreihen(_ context.Context, m domain.Mail) error {
	s.mails = append(s.mails, m)
	return nil
}

func eingereiht(t *testing.T, n Nachricht) domain.Mail {
	t.Helper()
	s := &speicherattrappe{}
	if err := NeueWarteschlange(s, "https://orga.test/").Senden("mueller@schule.test", n); err != nil {
		t.Fatal(err)
	}
	return s.mails[0]
}

// Beide Fassungen sagen dasselbe; was Menschen schreiben, bleibt Text und behält seine Umbrüche.
func TestNachricht_HTMLUndText(t *testing.T) {
	m := eingereiht(t, Nachricht{
		TaskID: 7, Betreff: "Genehmigt: Kunst & Musik", Kopf: "Genehmigt", Satz: "Ihr Antrag ist genehmigt.",
		Zitat: "Bus <selbst> bestellen.\nViel Spaß!", Angaben: []Angabe{{"Klasse", "7a & 7b"}},
		Knopf: "Antrag ansehen", Link: "https://orga.test/meine-antraege?antrag=7", Hinweis: "Bis bald.",
	})
	if m.An != "mueller@schule.test" || m.Betreff != "Genehmigt: Kunst & Musik" || m.TaskID == nil || *m.TaskID != 7 {
		t.Errorf("Mail: %+v", m)
	}
	for _, teil := range []string{
		`Bus &lt;selbst&gt; bestellen.<br>Viel Spaß!`, `7a &amp; 7b`, `href="https://orga.test/meine-antraege?antrag=7"`,
		`src="https://orga.test/logo-light.png"`, "Bis bald.",
	} {
		if !strings.Contains(m.HTML, teil) {
			t.Errorf("im HTML fehlt %q:\n%s", teil, m.HTML)
		}
	}
	want := `Genehmigt

Ihr Antrag ist genehmigt.

„Bus <selbst> bestellen.
Viel Spaß!“

Klasse: 7a & 7b

Antrag ansehen: https://orga.test/meine-antraege?antrag=7

Bis bald.

Diese E-Mail kommt automatisch aus Schul-Orga.
`
	if m.Text != want {
		t.Errorf("Text:\n%s\nerwartet:\n%s", m.Text, want)
	}
}

// Was fehlt, hinterlässt keine leeren Kästen.
func TestNachricht_NurDasNoetige(t *testing.T) {
	m := eingereiht(t, Nachricht{Betreff: "Frist", Kopf: "Frist", Satz: "Morgen."})
	if m.TaskID != nil || strings.Contains(m.HTML, "<a href=\"\"") || strings.Contains(m.HTML, "border-left") {
		t.Errorf("HTML:\n%s", m.HTML)
	}
	if m.Text != "Frist\n\nMorgen.\n\nDiese E-Mail kommt automatisch aus Schul-Orga.\n" {
		t.Errorf("Text: %q", m.Text)
	}
}
