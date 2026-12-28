// schulkonto.go – Anmelden mit dem Schulkonto: Der Mailserver der Schule prüft Name und Passwort
// (IMAP über TLS). Das Passwort geht nur dorthin und wird nirgends gespeichert.
package schulkonto

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"strings"

	"github.com/emersion/go-imap/client"
	"github.com/emersion/go-imap/commands"
)

// ErrMailserver: Der Mailserver hat nicht geantwortet. Über Name und Passwort sagt das nichts.
var ErrMailserver = errors.New("der Mailserver der Schule antwortet nicht")

// HoechstensZugleich: so viele Verbindungen öffnet dieser Server höchstens. Ein Dovecot nimmt ab Werk 100
// an, und die Mailprogramme der Schule brauchen auch welche.
const HoechstensZugleich = 50

var verbindungen = make(chan struct{}, HoechstensZugleich)

// Mailserver: wo die Schulkonten liegen und zu welcher Domain sie gehören.
type Mailserver struct {
	Host, Port, Domain string
}

// PruefeSchulkonto liefert die Adresse des Kontos. Der Name geht mit und ohne Domain. Jeder Fehler
// außer ErrMailserver heißt, dass Name oder Passwort nicht stimmen.
func (m Mailserver) PruefeSchulkonto(ctx context.Context, name, passwort string) (string, error) {
	name, domain, mitDomain := strings.Cut(strings.ToLower(strings.TrimSpace(name)), "@")
	switch {
	case name == "" || passwort == "":
		return "", errors.New("Name oder Passwort fehlt")
	case mitDomain && !strings.EqualFold(domain, m.Domain):
		return "", errors.New("keine Adresse der Schule")
	}
	adresse := name + "@" + m.Domain
	return adresse, anmelden(ctx, net.JoinHostPort(m.Host, m.Port), verschluesselung(m.Host), adresse, passwort)
}

func anmelden(ctx context.Context, server string, tlsConfig *tls.Config, adresse, passwort string) error {
	select {
	case verbindungen <- struct{}{}:
		defer func() { <-verbindungen }()
	case <-ctx.Done():
		return fmt.Errorf("%w: zu viele Anmeldungen zugleich", ErrMailserver)
	}
	leitung, err := (&tls.Dialer{Config: tlsConfig}).DialContext(ctx, "tcp", server)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrMailserver, err)
	}
	defer leitung.Close()
	// go-imap kennt keinen Kontext: Ist die Zeit um, geht die Leitung zu, und das Warten endet.
	defer context.AfterFunc(ctx, func() { _ = leitung.Close() })()

	c, err := client.New(leitung)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrMailserver, err)
	}
	defer c.Logout()
	// Statt c.Login: Execute trennt die Störung (Fehler) von der Ablehnung (Antwort des Servers).
	antwort, err := c.Execute(&commands.Login{Username: adresse, Password: passwort}, nil)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrMailserver, err)
	}
	if antwort.Code == "UNAVAILABLE" { // RFC 5530: Der Server kann das Konto gerade nicht prüfen.
		return fmt.Errorf("%w: %s", ErrMailserver, antwort.Info)
	}
	return antwort.Err()
}

func verschluesselung(host string) *tls.Config {
	return &tls.Config{
		ServerName: host,
		MinVersion: tls.VersionTLS12,
		CipherSuites: []uint16{
			tls.TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384,
			tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384,
			tls.TLS_ECDHE_ECDSA_WITH_CHACHA20_POLY1305,
			tls.TLS_ECDHE_RSA_WITH_CHACHA20_POLY1305,
			tls.TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256,
			tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256,
		},
	}
}
