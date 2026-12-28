package schulkonto

import (
	"bufio"
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"net"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// mailserver antwortet auf LOGIN mit antwort (ohne Kennung), begrüßt mit gruss und schweigt, wo
// etwas davon leer ist. Er liefert seine Adresse, die Verschlüsselung dazu und was er empfing.
func mailserver(t *testing.T, gruss, antwort string) (string, *tls.Config, <-chan string) {
	t.Helper()
	vorlage := httptest.NewTLSServer(nil) // nur für sein Zertifikat auf 127.0.0.1
	t.Cleanup(vorlage.Close)
	l, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{Certificates: vorlage.TLS.Certificates})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	empfangen := make(chan string, 1)
	go func() {
		conn, err := l.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		if gruss != "" {
			_, _ = conn.Write([]byte(gruss + "\r\n"))
		}
		zeilen := bufio.NewScanner(conn)
		for zeilen.Scan() {
			kennung, befehl, _ := strings.Cut(zeilen.Text(), " ")
			erwidern := kennung + " OK fertig"
			switch {
			case strings.HasPrefix(befehl, "LOGIN"):
				empfangen <- befehl
				if antwort == "" {
					continue
				}
				erwidern = kennung + " " + antwort
			case befehl == "CAPABILITY":
				erwidern = "* CAPABILITY IMAP4rev1\r\n" + erwidern
			case befehl == "LOGOUT":
				erwidern = "* BYE\r\n" + erwidern
			}
			_, _ = conn.Write([]byte(erwidern + "\r\n"))
		}
	}()
	vertraut := x509.NewCertPool()
	vertraut.AddCert(vorlage.Certificate())
	return l.Addr().String(), &tls.Config{RootCAs: vertraut}, empfangen
}

const gruss = "* OK IMAP4rev1 bereit"

func TestAnmelden(t *testing.T) {
	for name, f := range map[string]struct {
		gruss, antwort string
		ok, stoerung   bool
	}{
		"richtiges Passwort":       {gruss, "OK [CAPABILITY IMAP4rev1] angemeldet", true, false},
		"falsches Passwort":        {gruss, "NO [AUTHENTICATIONFAILED] Authentication failed.", false, false},
		"Server kann nicht prüfen": {gruss, "NO [UNAVAILABLE] Temporary authentication failure.", false, true},
		"Server lehnt ab":          {"* BYE zu viele Verbindungen", "", false, true},
		"Server schweigt":          {"", "", false, true},
		"keine Antwort auf Zugang": {gruss, "", false, true},
	} {
		t.Run(name, func(t *testing.T) {
			server, tlsConfig, empfangen := mailserver(t, f.gruss, f.antwort)
			ctx, abbrechen := context.WithTimeout(t.Context(), 300*time.Millisecond)
			defer abbrechen()
			err := anmelden(ctx, server, tlsConfig, "anna@schule.test", `ge"heim`)
			if (err == nil) != f.ok || errors.Is(err, ErrMailserver) != f.stoerung {
				t.Fatalf("Fehler %v; erwartet: angemeldet %v, Störung %v", err, f.ok, f.stoerung)
			}
			if f.antwort != "" {
				if befehl := <-empfangen; befehl != `LOGIN "anna@schule.test" "ge\"heim"` {
					t.Errorf("gesendet: %s", befehl)
				}
			}
		})
	}
}

func TestAnmeldenOhneMailserver(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := l.Addr().String()
	l.Close()
	if err := anmelden(t.Context(), server, &tls.Config{}, "anna@schule.test", "x"); !errors.Is(err, ErrMailserver) {
		t.Errorf("Fehler %v, erwartet ErrMailserver", err)
	}
}

// Alle Verbindungen sind vergeben: Wer dann kommt, wartet, und eine Störung ist es erst, wenn die Zeit um ist.
func TestAnmeldenWartetAufEineVerbindung(t *testing.T) {
	for range HoechstensZugleich {
		verbindungen <- struct{}{}
	}
	server, tlsConfig, _ := mailserver(t, gruss, "OK angemeldet")
	ctx, abbrechen := context.WithTimeout(t.Context(), 20*time.Millisecond)
	defer abbrechen()
	if err := anmelden(ctx, server, tlsConfig, "anna@schule.test", "x"); !errors.Is(err, ErrMailserver) {
		t.Errorf("ohne freie Verbindung: %v, erwartet ErrMailserver", err)
	}
	time.AfterFunc(20*time.Millisecond, func() { <-verbindungen })
	if err := anmelden(t.Context(), server, tlsConfig, "anna@schule.test", "x"); err != nil {
		t.Errorf("nach dem Warten: %v", err)
	}
	for len(verbindungen) > 0 {
		<-verbindungen
	}
}

// Was schon am Namen scheitert, fragt den Mailserver nicht; der Rest geht mit der ganzen Adresse hin.
func TestPruefeSchulkontoName(t *testing.T) {
	m := Mailserver{Host: "127.0.0.1", Port: "1", Domain: "schule.test"}
	for name, fragt := range map[string]bool{
		"": false, "  ": false, "@schule.test": false, "anna@anderswo.test": false, "anna@schule.test@anderswo.test": false,
		"anna": true, " Anna@Schule.TEST ": true,
	} {
		if _, err := m.PruefeSchulkonto(t.Context(), name, "x"); errors.Is(err, ErrMailserver) != fragt {
			t.Errorf("%q: %v, erwartet Anfrage %v", name, err, fragt)
		}
	}
	if adresse, _ := m.PruefeSchulkonto(t.Context(), " Anna@Schule.TEST ", "x"); adresse != "anna@schule.test" {
		t.Errorf("Adresse %q", adresse)
	}
	if _, err := m.PruefeSchulkonto(t.Context(), "anna", ""); err == nil || errors.Is(err, ErrMailserver) {
		t.Errorf("ohne Passwort: %v", err)
	}
}
