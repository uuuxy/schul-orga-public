package mail

// Der Weg über die Leitung: ein kleiner Mailserver mit STARTTLS nimmt die Mail an, gelesen wird sie
// wie von einem Mailprogramm.

import (
	"bufio"
	"crypto/tls"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net"
	"net/http/httptest"
	netmail "net/mail"
	"slices"
	"strings"
	"testing"

	"schul-orga/backend/internal/config"
	"schul-orga/backend/internal/domain"
)

// mailserver nimmt eine Verbindung an; arten sind seine Anmeldearten, rcpt seine Antwort auf den
// Empfänger. Zurück kommen die Befehle und die Mail.
func mailserver(t *testing.T, arten, rcpt string) (config.EmailConfig, <-chan []string, <-chan string) {
	t.Helper()
	zert := httptest.NewTLSServer(nil)
	t.Cleanup(zert.Close)
	ohr, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ohr.Close() })
	befehle, mails := make(chan []string, 1), make(chan string, 1)
	go func() {
		conn, err := ohr.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		var gehoert []string
		defer func() { befehle <- gehoert }()
		r := bufio.NewReader(conn)
		sag := func(zeile string) { _, _ = io.WriteString(conn, zeile+"\r\n") }
		sag("220 bereit")
		for {
			zeile, err := r.ReadString('\n')
			if err != nil {
				return
			}
			zeile = strings.TrimSpace(zeile)
			gehoert = append(gehoert, zeile)
			switch befehl, _, _ := strings.Cut(zeile, " "); befehl {
			case "EHLO":
				sag("250-hallo\r\n250-STARTTLS\r\n250 AUTH " + arten)
			case "STARTTLS":
				sag("220 los")
				conn = tls.Server(conn, &tls.Config{Certificates: zert.TLS.Certificates})
				r = bufio.NewReader(conn)
			case "AUTH":
				if strings.HasPrefix(zeile, "AUTH LOGIN") {
					sag("334 VXNlcm5hbWU6")
					_, _ = r.ReadString('\n')
					sag("334 UGFzc3dvcmQ6")
					_, _ = r.ReadString('\n')
				}
				sag("235 ok")
			case "RCPT":
				sag(rcpt)
			case "DATA":
				sag("354 los")
				var mail strings.Builder
				for {
					z, err := r.ReadString('\n')
					if err != nil || z == ".\r\n" {
						break
					}
					mail.WriteString(strings.TrimPrefix(z, "."))
				}
				mails <- mail.String()
				sag("250 angenommen")
			case "QUIT":
				sag("221 bis bald")
				return
			default:
				sag("250 ok")
			}
		}
	}()
	host, port, _ := net.SplitHostPort(ohr.Addr().String())
	return config.EmailConfig{SMTPHost: host, SMTPPort: port, SMTPUser: "orga", SMTPPass: "geheim", SMTPFrom: "orga@schule.test",
		SMTPSkipVerify: true, ReplyTo: "sekretariat@schule.test"}, befehle, mails
}

func TestVerschicken(t *testing.T) {
	zugang, befehle, mails := mailserver(t, "PLAIN LOGIN", "250 ok")
	inhalt := []byte(strings.Repeat("Termin;Ort\n", 30))
	err := NewMailer(zugang, "https://orga.test").Verschicken(
		domain.Mail{An: "mueller@schule.test", Betreff: "Geändert: Ausflug über Ostern", HTML: "<p>Größe</p>", Text: "Größe\n.\nEnde"},
		Anhang{Name: "termine_kw3.csv", Typ: "text/csv; charset=utf-8", Inhalt: inhalt})
	if err != nil {
		t.Fatal(err)
	}
	if b := <-befehle; !slices.Contains(b, "AUTH LOGIN") || !slices.ContainsFunc(b, func(z string) bool { return strings.HasPrefix(z, "MAIL FROM:<orga@schule.test>") }) {
		t.Errorf("Befehle: %q", b)
	}
	mail, err := netmail.ReadMessage(strings.NewReader(<-mails))
	if err != nil {
		t.Fatal(err)
	}
	betreff, _ := new(mime.WordDecoder).DecodeHeader(mail.Header.Get("Subject"))
	if betreff != "Geändert: Ausflug über Ostern" || mail.Header.Get("From") != `"Schul-Orga" <orga@schule.test>` ||
		mail.Header.Get("Reply-To") != "sekretariat@schule.test" || mail.Header.Get("Auto-Submitted") != "auto-generated" ||
		!strings.HasSuffix(mail.Header.Get("Message-ID"), "@orga.test>") {
		t.Errorf("Kopfzeilen: %v", mail.Header)
	}
	teile := teileVon(t, mail.Header.Get("Content-Type"), mail.Body)
	if len(teile) != 2 || !strings.HasPrefix(teile[0].typ, "multipart/alternative") {
		t.Fatalf("Teile: %+v", teile)
	}
	fassungen := teileVon(t, teile[0].typ, strings.NewReader(teile[0].inhalt))
	if len(fassungen) != 2 || strings.ReplaceAll(fassungen[0].inhalt, "\r\n", "\n") != "Größe\n.\nEnde" || fassungen[1].inhalt != "<p>Größe</p>" {
		t.Errorf("Fassungen: %+v", fassungen)
	}
	if teile[1].name != "termine_kw3.csv" || !strings.HasPrefix(teile[1].inhalt, "VGVybWluO09ydApUZXJtaW47T3J0") {
		t.Errorf("Anhang: %+v", teile[1])
	}
}

type teil struct{ typ, name, inhalt string }

func teileVon(t *testing.T, typ string, r io.Reader) []teil {
	t.Helper()
	_, angaben, err := mime.ParseMediaType(typ)
	if err != nil {
		t.Fatal(err)
	}
	var teile []teil
	for leser := multipart.NewReader(r, angaben["boundary"]); ; {
		p, err := leser.NextPart()
		if errors.Is(err, io.EOF) {
			return teile
		}
		if err != nil {
			t.Fatal(err)
		}
		inhalt, _ := io.ReadAll(p)
		teile = append(teile, teil{p.Header.Get("Content-Type"), p.FileName(), string(inhalt)})
	}
}

// Kennt der Server die Adresse nicht, hilft kein neuer Versuch; ist er nur gerade beschäftigt, schon.
func TestVerschicken_AbgelehnteAdresse(t *testing.T) {
	for antwort, endgueltig := range map[string]bool{"550 unbekannt": true, "451 später": false} {
		zugang, befehle, _ := mailserver(t, "PLAIN", antwort)
		err := NewMailer(zugang, "").Verschicken(domain.Mail{An: "tippfehler@schule.test", Betreff: "x", Text: "x"})
		if err == nil || errors.Is(err, ErrAdresse) != endgueltig {
			t.Errorf("%s: %v", antwort, err)
		}
		if b := <-befehle; !slices.ContainsFunc(b, func(z string) bool { return strings.HasPrefix(z, "AUTH PLAIN") }) {
			t.Errorf("Der Server bietet nur PLAIN an: %q", b)
		}
	}
}

// Ein Umbruch im Betreff (aus dem Titel eines Antrags) wird keine eigene Kopfzeile.
func TestUmschlag_BetreffOhneUmbruch(t *testing.T) {
	zugang, _, mails := mailserver(t, "LOGIN", "250 ok")
	if err := NewMailer(zugang, "").Verschicken(domain.Mail{An: "a@schule.test", Betreff: "Hallo\r\nBcc: alle@schule.test", Text: "x"}); err != nil {
		t.Fatal(err)
	}
	mail, err := netmail.ReadMessage(strings.NewReader(<-mails))
	if err != nil || mail.Header.Get("Bcc") != "" {
		t.Errorf("Bcc %q, Fehler %v", mail.Header.Get("Bcc"), err)
	}
}
