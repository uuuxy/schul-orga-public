package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"schul-orga/backend/internal/domain"
)

// schreibeLehrkraft trägt ein, wer zu Adresse und Kürzel gehört. Die Zeile mit der Adresse bekommt
// das Kürzel, auch eine entfernte, die damit zurückkommt. Gibt es keine, wird die Zeile ohne Adresse
// mit diesem Kürzel zur Lehrkraft, sonst kommt eine neue dazu. Wer ohne Namen zurückkommt, behält seinen.
// Auch ihre Anträge nennen sie von da an mit diesem Kürzel.
func schreibeLehrkraft(ctx context.Context, tx *sql.Tx, l domain.Lehrkraft) error {
	id, err := lehrkraftID(ctx, tx, `
		SELECT id FROM users WHERE email = $1 ORDER BY deleted_at DESC NULLS FIRST LIMIT 1`, l.Email)
	if err != nil {
		return err
	}
	ohneAdresse, err := lehrkraftID(ctx, tx, `
		SELECT id FROM users WHERE kuerzel = $1 AND email IS NULL AND deleted_at IS NULL`, l.Kuerzel)
	if err != nil {
		return err
	}
	switch {
	case id == 0 && ohneAdresse == 0:
		err = tx.QueryRowContext(ctx, `INSERT INTO users (email, kuerzel) VALUES ($1, $2) RETURNING id`, l.Email, l.Kuerzel).Scan(&id)
	case id == 0:
		id = ohneAdresse
	case ohneAdresse != 0:
		err = zusammenlegen(ctx, tx, ohneAdresse, id)
	}
	if err == nil {
		_, err = tx.ExecContext(ctx, `
			UPDATE users SET email = $2, kuerzel = $3, deleted_at = NULL,
				first_name = CASE WHEN $4 = '' AND deleted_at IS NOT NULL THEN first_name ELSE $4 END,
				last_name = CASE WHEN $5 = '' AND deleted_at IS NOT NULL THEN last_name ELSE $5 END
			WHERE id = $1`, id, l.Email, l.Kuerzel, l.Vorname, l.Nachname)
	}
	if err == nil {
		_, err = tx.ExecContext(ctx, `
			UPDATE tasks SET teacher_code = $2 WHERE LOWER(requestor_email) = $1 AND teacher_code IS DISTINCT FROM $2`, l.Email, l.Kuerzel)
	}
	if err != nil {
		return fmt.Errorf("Lehrkraft %s eintragen: %w", l.Kuerzel, duplicateOr(err))
	}
	return nil
}

func lehrkraftID(ctx context.Context, tx *sql.Tx, abfrage, wert string) (id int, err error) {
	err = tx.QueryRowContext(ctx, abfrage, wert).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return id, err
}

// zusammenlegen gibt der Lehrkraft, was an der Zeile ohne Adresse hängt (Fächer, Zuteilungen), und
// löscht diese Zeile. Was die Lehrkraft davon schon hat, geht mit.
func zusammenlegen(ctx context.Context, tx *sql.Tx, ohneAdresse, lehrkraft int) error {
	for _, umzug := range []string{
		`UPDATE teacher_qualifications p SET user_id = $2 WHERE user_id = $1 AND NOT EXISTS (
			SELECT 1 FROM teacher_qualifications q WHERE q.user_id = $2 AND q.subject_id = p.subject_id)`,
		`UPDATE zuteilungen p SET user_id = $2 WHERE user_id = $1 AND NOT EXISTS (
			SELECT 1 FROM zuteilungen z WHERE z.user_id = $2 AND z.school_year = p.school_year
				AND z.class_id = p.class_id AND z.subject_id = p.subject_id)`,
	} {
		if _, err := tx.ExecContext(ctx, umzug, ohneAdresse, lehrkraft); err != nil {
			return err
		}
	}
	_, err := tx.ExecContext(ctx, `DELETE FROM users WHERE id = $1`, ohneAdresse)
	return err
}
