// mailer.go – Der Mailer schickt eine fertige Mail über den Mailserver der Schule hinaus.
package mail

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	netmail "net/mail"
	"net/textproto"
	"net/url"
	"time"

	"schul-orga/backend/internal/config"
	"schul-orga/backend/internal/domain"
)

// ErrAdresse: Der Mailserver nimmt für diese Adresse nichts an, ein neuer Versuch hilft nicht.
var ErrAdresse = errors.New("der Mailserver kennt die Adresse nicht")

// Mailer kennt den Mailserver.
type Mailer struct {
	zugang config.EmailConfig
	domain string // für die Message-ID
}

// Anhang ist eine Datei an einer Mail.
type Anhang struct {
	Name   string
	Typ    string // etwa „text/calendar“
	Inhalt []byte
}

func NewMailer(zugang config.EmailConfig, appURL string) *Mailer {
	if zugang.SMTPSkipVerify {
		slog.Warn("[MAIL] SMTP_SKIP_VERIFY ist eingeschaltet: Das Zertifikat des Mailservers wird nicht geprüft")
	}
	m := &Mailer{zugang: zugang, domain: "localhost"}
	if u, err := url.Parse(appURL); err == nil && u.Hostname() != "" {
		m.domain = u.Hostname()
	}
	return m
}

// Verschicken schickt die Mail sofort. Ohne Mailserver (SMTP_HOST leer oder „mock“) steht sie nur im
// Protokoll.
func (m *Mailer) Verschicken(mail domain.Mail, anhaenge ...Anhang) error {
	if m.zugang.SMTPHost == "" || m.zugang.SMTPHost == "mock" {
		slog.Info("[MAIL] Ohne Mailserver nicht verschickt", "an", mail.An, "betreff", mail.Betreff)
		return nil
	}
	von, err := netmail.ParseAddress(m.zugang.SMTPFrom)
	if err != nil {
		return fmt.Errorf("Absender SMTP_FROM: %w", err)
	}
	if von.Name == "" {
		von.Name = "Schul-Orga"
	}
	umschlag, err := m.umschlag(von, mail, anhaenge, time.Now())
	if err != nil {
		return fmt.Errorf("Mail bauen: %w", err)
	}
	return m.uebertragen(von.Address, mail.An, umschlag)
}

// umschlag baut die Mail, wie sie über die Leitung geht: Kopfzeilen, Text und HTML zur Wahl, danach
// die Anhänge.
func (m *Mailer) umschlag(von *netmail.Address, mail domain.Mail, anhaenge []Anhang, jetzt time.Time) ([]byte, error) {
	var b bytes.Buffer
	teile := multipart.NewWriter(&b)
	kopf := [][2]string{
		{"From", von.String()},
		{"To", mail.An},
		{"Reply-To", m.zugang.ReplyTo},
		{"Subject", mime.QEncoding.Encode("utf-8", mail.Betreff)},
		{"Date", jetzt.Format(time.RFC1123Z)},
		{"Message-ID", fmt.Sprintf("<%d.schul-orga@%s>", jetzt.UnixNano(), m.domain)},
		{"Auto-Submitted", "auto-generated"}, // Abwesenheitsnotizen antworten darauf nicht
		{"MIME-Version", "1.0"},
		{"Content-Type", "multipart/mixed; boundary=" + teile.Boundary()},
	}
	for _, z := range kopf {
		if z[1] != "" {
			b.WriteString(z[0] + ": " + z[1] + "\r\n")
		}
	}
	b.WriteString("\r\n")
	if err := schreibeInhalt(teile, mail); err != nil {
		return nil, err
	}
	for _, a := range anhaenge {
		if err := schreibeAnhang(teile, a); err != nil {
			return nil, err
		}
	}
	return b.Bytes(), teile.Close()
}

// schreibeInhalt: Text und HTML als zwei Fassungen desselben Inhalts, das Mailprogramm wählt.
func schreibeInhalt(teile *multipart.Writer, mail domain.Mail) error {
	var b bytes.Buffer
	fassungen := multipart.NewWriter(&b)
	for _, f := range [][2]string{{"text/plain", mail.Text}, {"text/html", mail.HTML}} {
		if f[1] == "" {
			continue
		}
		teil, err := fassungen.CreatePart(textproto.MIMEHeader{
			"Content-Type":              {f[0] + "; charset=UTF-8"},
			"Content-Transfer-Encoding": {"quoted-printable"},
		})
		if err != nil {
			return err
		}
		qp := quotedprintable.NewWriter(teil)
		if _, err := io.WriteString(qp, f[1]); err != nil {
			return err
		}
		if err := qp.Close(); err != nil {
			return err
		}
	}
	if err := fassungen.Close(); err != nil {
		return err
	}
	teil, err := teile.CreatePart(textproto.MIMEHeader{
		"Content-Type": {"multipart/alternative; boundary=" + fassungen.Boundary()},
	})
	if err != nil {
		return err
	}
	_, err = teil.Write(b.Bytes())
	return err
}

func schreibeAnhang(teile *multipart.Writer, a Anhang) error {
	teil, err := teile.CreatePart(textproto.MIMEHeader{
		"Content-Type":              {a.Typ},
		"Content-Transfer-Encoding": {"base64"},
		"Content-Disposition":       {mime.FormatMediaType("attachment", map[string]string{"filename": a.Name})},
	})
	if err != nil {
		return err
	}
	code := base64.StdEncoding.EncodeToString(a.Inhalt)
	for len(code) > 76 { // RFC 2045: höchstens 76 Zeichen je Zeile
		if _, err := io.WriteString(teil, code[:76]+"\r\n"); err != nil {
			return err
		}
		code = code[76:]
	}
	_, err = io.WriteString(teil, code+"\r\n")
	return err
}
