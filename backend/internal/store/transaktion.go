package store

import (
	"context"
	"database/sql"
	"fmt"
)

// lesend: die Datenbank selbst oder eine laufende Transaktion.
type lesend interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

// inTransaktion führt die Schritte ganz aus oder gar nicht.
func (s *Store) inTransaktion(ctx context.Context, schritte func(tx *sql.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("Transaktion beginnen: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if err := schritte(tx); err != nil {
		return err
	}
	return tx.Commit()
}
