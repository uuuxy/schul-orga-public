// smtp_transport.go – die Verbindung zum Mailserver (STARTTLS, etwa Port 587).
package mail

import (
	"crypto/tls"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/smtp"
	"net/textproto"
	"strings"
	"time"
)

// uebertragen übergibt die fertige Mail dem Mailserver.
func (m *Mailer) uebertragen(von, an string, umschlag []byte) error {
	z := m.zugang
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(z.SMTPHost, z.SMTPPort), 15*time.Second)
	if err != nil {
		return fmt.Errorf("Verbindung zum Mailserver: %w", err)
	}
	// Eine Frist für die ganze Sitzung: Ein hängender Server hält die Warteschlange nicht auf.
	_ = conn.SetDeadline(time.Now().Add(60 * time.Second))
	client, err := smtp.NewClient(conn, z.SMTPHost)
	if err != nil {
		_ = conn.Close()
		return fmt.Errorf("Begrüßung des Mailservers: %w", err)
	}
	defer client.Close()

	if err := client.StartTLS(&tls.Config{ServerName: z.SMTPHost, InsecureSkipVerify: z.SMTPSkipVerify}); err != nil {
		return fmt.Errorf("STARTTLS: %w", err)
	}
	if err := m.anmelden(client); err != nil {
		return fmt.Errorf("Anmeldung am Mailserver: %w", err)
	}
	if err := client.Mail(von); err != nil {
		return fmt.Errorf("Absender: %w", err)
	}
	if err := client.Rcpt(an); err != nil {
		var antwort *textproto.Error
		if errors.As(err, &antwort) && antwort.Code >= 500 {
			return fmt.Errorf("%w: %w", ErrAdresse, err)
		}
		return fmt.Errorf("Empfänger: %w", err)
	}
	w, err := client.Data()
	if err != nil {
		return fmt.Errorf("Inhalt: %w", err)
	}
	if _, err := w.Write(umschlag); err != nil {
		return fmt.Errorf("Inhalt: %w", err)
	}
	if err := w.Close(); err != nil {
		return fmt.Errorf("Inhalt: %w", err)
	}
	if err := client.Quit(); err != nil {
		slog.Warn("[MAIL] Der Mailserver hat sich nicht verabschiedet, die Mail hat er angenommen", "error", err)
	}
	return nil
}

// anmelden: mit LOGIN, das auch ältere Server können; bietet der Server es nicht an, mit PLAIN.
// Nacheinander probieren geht nicht, nach einer Ablehnung ist die Verbindung zu.
func (m *Mailer) anmelden(client *smtp.Client) error {
	z := m.zugang
	if _, arten := client.Extension("AUTH"); strings.Contains(arten, "PLAIN") && !strings.Contains(arten, "LOGIN") {
		return client.Auth(smtp.PlainAuth("", z.SMTPUser, z.SMTPPass, z.SMTPHost))
	}
	return client.Auth(LoginAuth(z.SMTPUser, z.SMTPPass))
}
