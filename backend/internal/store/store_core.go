// store_core.go – Kern-Datenbankoperationen.
//
// Enthält grundlegende CRUD-Operationen die paketübergreifend genutzt werden.
package store

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"time"

	_ "github.com/lib/pq"
	"github.com/pressly/goose/v3"
)

//go:embed migrations_pg/*.sql
var embedMigrationsPg embed.FS

// Store implementiert das Repository für PostgreSQL.
type Store struct {
	db     *sql.DB
	driver string
}

// DB liefert die Verbindung zur Datenbank.
func (s *Store) DB() *sql.DB {
	return s.db
}

// NewStore erstellt eine neue Store-Instanz mit Driver und DSN.
func NewStore(driver, dsn string) (*Store, error) {
	if driver != "postgres" {
		return nil, fmt.Errorf("unsupported driver: %s (only postgres is supported)", driver)
	}

	db, err := sql.Open(driver, dsn)
	if err != nil {
		return nil, fmt.Errorf("NewStore failed: %w", err)
	}

	// Mit Frist statt unbegrenzt: Ein nicht erreichbarer DB-Host soll den
	// Serverstart sauber scheitern lassen, nicht hängen.
	pingCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := db.PingContext(pingCtx); err != nil {
		return nil, fmt.Errorf("NewStore failed: %w", err)
	}

	// Postgres lässt von sich aus 100 Verbindungen zu, auch die Sicherung braucht eine. Sind alle
	// vergeben, wartet die nächste Anfrage kurz. Offen bleiben alle: Eine neue kostet mehr als die
	// meisten Abfragen, und mit weniger baute der Server unter Last ständig welche auf und wieder ab.
	db.SetMaxOpenConns(50)
	db.SetMaxIdleConns(50)
	db.SetConnMaxLifetime(5 * time.Minute)

	s := &Store{db: db, driver: driver}
	if err := s.init(); err != nil {
		return nil, fmt.Errorf("NewStore failed: %w", err)
	}

	return s, nil
}

// init führt Datenbank-Migrationen aus.
func (s *Store) init() error {
	return RunMigrations(s.db)
}

// RunMigrations bringt die Datenbank auf den Stand der eingebauten Migrationen, beim Start des
// Servers und in den Tests auf demselben Weg.
func RunMigrations(db *sql.DB) error {
	goose.SetBaseFS(embedMigrationsPg)
	if err := goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf("failed to set dialect: %w", err)
	}

	if err := goose.Up(db, "migrations_pg"); err != nil {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	return nil
}

// Ping prüft die Datenbankverbindung.
func (s *Store) Ping() error {
	return s.db.Ping()
}
