// store_mail_queue.go – Die Warteschlange der E-Mails. Eine Mail ist PENDING, FAILED (gescheitert,
// kommt noch einmal dran), PROCESSING (wird gerade verschickt), SENT oder FAILED_PERMANENT.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"schul-orga/backend/internal/domain"
)

// MailEinreihen legt eine Mail in die Warteschlange.
func (s *Store) MailEinreihen(ctx context.Context, m domain.Mail) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO mail_queue (recipient, subject, body, text, task_id)
		VALUES ($1, $2, $3, $4, $5)`, m.An, m.Betreff, m.HTML, m.Text, m.TaskID)
	if err != nil {
		return fmt.Errorf("MailEinreihen: %w", err)
	}
	return nil
}

// NaechsteMail gibt die älteste fällige Mail und reserviert sie für zehn Minuten; nil, wenn keine
// ansteht. Geht der Server mitten im Versand aus, ist sie nach der Frist wieder dran.
func (s *Store) NaechsteMail(ctx context.Context) (*domain.Mail, error) {
	var m domain.Mail
	err := s.db.QueryRowContext(ctx, `
		UPDATE mail_queue SET status = 'PROCESSING', next_attempt_at = NOW() + INTERVAL '10 minutes', updated_at = NOW()
		WHERE id = (
			SELECT id FROM mail_queue
			WHERE status IN ('PENDING', 'FAILED', 'PROCESSING') AND (next_attempt_at IS NULL OR next_attempt_at <= NOW())
			ORDER BY id LIMIT 1 FOR UPDATE SKIP LOCKED)
		RETURNING id, recipient, subject, body, text, retries, task_id, created_at`).
		Scan(&m.ID, &m.An, &m.Betreff, &m.HTML, &m.Text, &m.Versuche, &m.TaskID, &m.Erstellt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("NaechsteMail: %w", err)
	}
	return &m, nil
}

// MailVerschickt hakt eine Mail ab.
func (s *Store) MailVerschickt(ctx context.Context, id int) error {
	_, err := s.db.ExecContext(ctx, `
		UPDATE mail_queue SET status = 'SENT', last_error = NULL, next_attempt_at = NULL, updated_at = NOW()
		WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("MailVerschickt: %w", err)
	}
	return nil
}

// MailGescheitert merkt sich, woran es lag, und wann der nächste Versuch kommt; ohne wieder ist
// Schluss.
func (s *Store) MailGescheitert(ctx context.Context, id int, grund string, wieder *time.Time) error {
	_, err := s.db.ExecContext(ctx, `
		UPDATE mail_queue
		SET status = CASE WHEN $3::timestamptz IS NULL THEN 'FAILED_PERMANENT' ELSE 'FAILED' END,
		    last_error = $2, next_attempt_at = $3, retries = retries + 1, updated_at = NOW()
		WHERE id = $1`, id, grund, wieder)
	if err != nil {
		return fmt.Errorf("MailGescheitert: %w", err)
	}
	return nil
}

// MailsWiederFaellig: Was gescheitert ist, wartet seine Pause nicht ab.
func (s *Store) MailsWiederFaellig(ctx context.Context) error {
	if _, err := s.db.ExecContext(ctx, `UPDATE mail_queue SET next_attempt_at = NULL WHERE status = 'FAILED'`); err != nil {
		return fmt.Errorf("MailsWiederFaellig: %w", err)
	}
	return nil
}

// Mailstau zählt, was seit einer halben Stunde oder länger wartet und zuletzt versucht wurde, nachdem
// die letzte Mail hinausging: Dann liegt es am Versandkonto. Kommen andere Mails durch, klemmt es nur
// bei einer Adresse, und es ist kein Stau. Mit zählt, was der Versand nach domain.MailFrist aufgegeben
// hat; was er früher aufgibt, hat eine falsche Adresse.
func (s *Store) Mailstau(ctx context.Context) (stau domain.Mailstau, err error) {
	err = s.db.QueryRowContext(ctx, `
		SELECT COUNT(*), MIN(created_at) FROM mail_queue
		WHERE (status IN ('PENDING', 'FAILED', 'PROCESSING')
		       OR (status = 'FAILED_PERMANENT' AND updated_at - created_at >= make_interval(secs => $1)))
		  AND created_at < NOW() - INTERVAL '30 minutes'
		  AND updated_at > COALESCE((SELECT MAX(updated_at) FROM mail_queue WHERE status = 'SENT'), '-infinity')`, domain.MailFrist.Seconds()).
		Scan(&stau.Anzahl, &stau.Seit)
	if err != nil {
		return stau, fmt.Errorf("Mailstau: %w", err)
	}
	return stau, nil
}

// MailsAufraeumen leert verschickte Mails nach einem Tag (darin stehen Links und Angaben aus den
// Anträgen) und löscht die Einträge nach 30 Tagen, endgültig gescheiterte nach 90.
func (s *Store) MailsAufraeumen(ctx context.Context) (int64, error) {
	if _, err := s.db.ExecContext(ctx, `
		UPDATE mail_queue SET body = '', text = ''
		WHERE status = 'SENT' AND body <> '' AND updated_at < NOW() - INTERVAL '1 day'`); err != nil {
		return 0, fmt.Errorf("MailsAufraeumen: %w", err)
	}
	res, err := s.db.ExecContext(ctx, `
		DELETE FROM mail_queue
		WHERE (status = 'SENT' AND updated_at < NOW() - INTERVAL '30 days')
		   OR (status = 'FAILED_PERMANENT' AND updated_at < NOW() - INTERVAL '90 days')`)
	if err != nil {
		return 0, fmt.Errorf("MailsAufraeumen: %w", err)
	}
	return res.RowsAffected()
}
