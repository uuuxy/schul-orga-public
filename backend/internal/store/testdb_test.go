package store

// Store-Tests gegen eine echte Postgres statt gegen Attrappen (docs/ERLEDIGT.md, Schritt 7).
//
// TEST_DATABASE_URL zeigt auf einen Postgres-Server, auf dem der Benutzer Datenbanken anlegen
// darf; scripts/go-test.sh setzt sie wie scripts/e2e.sh. Eine Vorlage wird einmal je Testlauf
// migriert, jeder Test bekommt daraus eine eigene Wegwerf-Datenbank: Tests sehen einander
// nicht, die Daten der Migrationen (Kategorien, Fächer …) sind trotzdem da.

import (
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/lib/pq"
)

var (
	vorlageEinmal   sync.Once
	vorlageName     = fmt.Sprintf("schul_orga_test_vorlage_%d", os.Getpid())
	vorlageFehler   error
	testDBZaehler   atomic.Int64
	vorlageAngelegt atomic.Bool
)

func TestMain(m *testing.M) {
	code := m.Run()
	if vorlageAngelegt.Load() {
		if err := mitServer(func(db *sql.DB) error { return loeschen(db, vorlageName) }); err != nil {
			fmt.Fprintln(os.Stderr, "Vorlage der Test-Datenbank nicht gelöscht:", err)
		}
	}
	os.Exit(code)
}

// NewTestStore liefert einen Store auf einer frischen, migrierten Wegwerf-Datenbank. Ohne
// TEST_DATABASE_URL wird der Test übersprungen, in der CI schlägt er fehl: Dort sollen die
// Store-Tests nie still ausfallen.
func NewTestStore(t *testing.T) *Store {
	t.Helper()
	if os.Getenv("TEST_DATABASE_URL") == "" {
		if os.Getenv("CI") != "" {
			t.Fatal("TEST_DATABASE_URL fehlt: In der CI laufen die Store-Tests gegen Postgres (scripts/go-test.sh).")
		}
		t.Skip("TEST_DATABASE_URL nicht gesetzt; ./scripts/go-test.sh setzt sie, sobald ein lokales Postgres läuft.")
	}
	vorlageEinmal.Do(func() { vorlageFehler = vorlageAnlegen() })
	if vorlageFehler != nil {
		t.Fatalf("Vorlage der Test-Datenbank: %v", vorlageFehler)
	}

	name := fmt.Sprintf("schul_orga_test_%d_%d", os.Getpid(), testDBZaehler.Add(1))
	err := mitServer(func(db *sql.DB) error {
		_, err := db.Exec("CREATE DATABASE " + pq.QuoteIdentifier(name) + " TEMPLATE " + pq.QuoteIdentifier(vorlageName))
		return err
	})
	if err != nil {
		t.Fatalf("Test-Datenbank anlegen: %v", err)
	}
	s, err := NewStore("postgres", dsnFuer(name))
	if err != nil {
		t.Fatalf("Test-Datenbank öffnen: %v", err)
	}
	t.Cleanup(func() {
		_ = s.db.Close()
		if err := mitServer(func(db *sql.DB) error { return loeschen(db, name) }); err != nil {
			t.Errorf("Test-Datenbank löschen: %v", err)
		}
	})
	return s
}

// vorlageAnlegen legt die Vorlage an und migriert sie. Danach darf keine Verbindung offen
// bleiben, sonst lässt Postgres sie nicht als TEMPLATE zu.
func vorlageAnlegen() error {
	err := mitServer(func(db *sql.DB) error {
		_, err := db.Exec("CREATE DATABASE " + pq.QuoteIdentifier(vorlageName))
		return err
	})
	if err != nil {
		return err
	}
	vorlageAngelegt.Store(true)
	s, err := NewStore("postgres", dsnFuer(vorlageName))
	if err != nil {
		return err
	}
	return s.db.Close()
}

// mitServer öffnet eine Verbindung zur Datenbank aus TEST_DATABASE_URL (meist „postgres“).
func mitServer(f func(*sql.DB) error) error {
	db, err := sql.Open("postgres", os.Getenv("TEST_DATABASE_URL"))
	if err != nil {
		return err
	}
	defer db.Close()
	return f(db)
}

func loeschen(db *sql.DB, name string) error {
	_, err := db.Exec("DROP DATABASE IF EXISTS " + pq.QuoteIdentifier(name) + " WITH (FORCE)")
	return err
}

// dsnFuer ersetzt den Datenbanknamen in TEST_DATABASE_URL.
func dsnFuer(name string) string {
	u, err := url.Parse(os.Getenv("TEST_DATABASE_URL"))
	if err != nil {
		panic(fmt.Sprintf("TEST_DATABASE_URL ist keine URL: %v", err))
	}
	u.Path = "/" + name
	return u.String()
}
