// lehrkraefte.go – Das Kollegium: lesen, eintragen, entfernen (Tabelle users, Migration 062).
//
// Wer entfernt ist, behält seine Zeile mit deleted_at und mit ihr Wünsche und Zuteilungen. Trägt
// die Schulleitung dieselbe Adresse wieder ein, ist alles wieder da; nach zwölf Monaten löscht
// LoescheEntfernte die Zeile und was an ihr hängt.
package store

import (
	"context"
	"database/sql"
	"fmt"

	"schul-orga/backend/internal/domain"

	"github.com/lib/pq"
)

const lehrkraftAbfrage = `
	SELECT id, COALESCE(email, ''), kuerzel, COALESCE(first_name, ''), COALESCE(last_name, '')
	FROM users WHERE deleted_at IS NULL`

func scanLehrkraft(scan func(...any) error) (l domain.Lehrkraft, err error) {
	err = scan(&l.ID, &l.Email, &l.Kuerzel, &l.Vorname, &l.Nachname)
	return l, err
}

// GetLehrkraefte liefert das Kollegium nach Kürzel.
func (s *Store) GetLehrkraefte(ctx context.Context) ([]domain.Lehrkraft, error) {
	return lehrkraefte(ctx, s.db)
}

func lehrkraefte(ctx context.Context, db lesend) ([]domain.Lehrkraft, error) {
	rows, err := db.QueryContext(ctx, lehrkraftAbfrage+` ORDER BY kuerzel`)
	if err != nil {
		return nil, fmt.Errorf("Lehrkräfte lesen: %w", err)
	}
	defer rows.Close()
	liste := []domain.Lehrkraft{}
	for rows.Next() {
		l, err := scanLehrkraft(rows.Scan)
		if err != nil {
			return nil, fmt.Errorf("Lehrkräfte lesen: %w", err)
		}
		liste = append(liste, l)
	}
	return liste, rows.Err()
}

// GetLehrkraft sucht nach der Adresse. Gehört sie nicht zum Kollegium, liefert sie sql.ErrNoRows.
func (s *Store) GetLehrkraft(ctx context.Context, email string) (domain.Lehrkraft, error) {
	l, err := scanLehrkraft(s.db.QueryRowContext(ctx, lehrkraftAbfrage+` AND email = LOWER($1)`, email).Scan)
	if err != nil {
		return l, fmt.Errorf("GetLehrkraft: %w", err)
	}
	return l, nil
}

// GetLehrkraftNachKuerzel sucht nach dem Kürzel; ohne Treffer sql.ErrNoRows.
func (s *Store) GetLehrkraftNachKuerzel(ctx context.Context, kuerzel string) (domain.Lehrkraft, error) {
	l, err := scanLehrkraft(s.db.QueryRowContext(ctx, lehrkraftAbfrage+` AND kuerzel = UPPER(TRIM($1))`, kuerzel).Scan)
	if err != nil {
		return l, fmt.Errorf("GetLehrkraftNachKuerzel: %w", err)
	}
	return l, nil
}

// SaveLehrkraft trägt eine Lehrkraft ein oder ändert sie, mit ID auch ihre Adresse (adresseUmziehen).
// Hat das Kürzel schon eine andere, liefert sie domain.ErrDuplicate.
func (s *Store) SaveLehrkraft(ctx context.Context, l domain.Lehrkraft) error {
	return s.inTransaktion(ctx, func(tx *sql.Tx) error {
		if l.ID != 0 {
			if err := adresseUmziehen(ctx, tx, l.ID, l.Email); err != nil {
				return err
			}
		}
		return schreibeLehrkraft(ctx, tx, l)
	})
}

// DeleteLehrkraft entfernt eine Lehrkraft; ohne Treffer sql.ErrNoRows.
func (s *Store) DeleteLehrkraft(ctx context.Context, id int) error {
	ergebnis, err := s.db.ExecContext(ctx, `UPDATE users SET deleted_at = NOW() WHERE id = $1 AND deleted_at IS NULL`, id)
	if err != nil {
		return fmt.Errorf("DeleteLehrkraft: %w", err)
	}
	if n, _ := ergebnis.RowsAffected(); n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// LehrkraefteAbgleichen macht die Liste zum Kollegium und liefert, was sich geändert hat. Wer ein
// anderes Kürzel bekommt, gibt das bisherige zuerst ab: So können zwei ihre Kürzel tauschen.
func (s *Store) LehrkraefteAbgleichen(ctx context.Context, liste []domain.Lehrkraft) (a domain.Kollegiumsabgleich, err error) {
	err = s.inTransaktion(ctx, func(tx *sql.Tx) error {
		heute, err := lehrkraefte(ctx, tx)
		if err != nil {
			return err
		}
		a = domain.VergleicheKollegium(heute, liste)
		schreiben, weg := a.Neu, []int{}
		for _, l := range a.Geaendert {
			schreiben, weg = append(schreiben, l.Lehrkraft), append(weg, l.ID)
		}
		for _, l := range a.Entfernt {
			weg = append(weg, l.ID)
		}
		if _, err := tx.ExecContext(ctx, `UPDATE users SET deleted_at = NOW() WHERE id = ANY($1)`, pq.Array(weg)); err != nil {
			return fmt.Errorf("Lehrkräfte entfernen: %w", err)
		}
		for _, l := range schreiben {
			if err := schreibeLehrkraft(ctx, tx, l); err != nil {
				return err
			}
		}
		return nil
	})
	return a, err
}

// LoescheEntfernte löscht endgültig, wer seit mehr als monate Monaten entfernt ist.
func (s *Store) LoescheEntfernte(ctx context.Context, monate int) (int64, error) {
	ergebnis, err := s.db.ExecContext(ctx, `
		DELETE FROM users WHERE deleted_at < NOW() - make_interval(months => $1)`, monate)
	if err != nil {
		return 0, fmt.Errorf("LoescheEntfernte: %w", err)
	}
	return ergebnis.RowsAffected()
}
