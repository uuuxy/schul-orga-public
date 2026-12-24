// Datei: duplikat.go – verletzte UNIQUE-Bedingungen als domain.ErrDuplicate.
package store

import (
	"errors"
	"fmt"

	"github.com/lib/pq"

	"schul-orga/backend/internal/domain"
)

// pgUniqueViolation ist der SQLSTATE, mit dem Postgres eine verletzte UNIQUE-Bedingung meldet.
const pgUniqueViolation = "23505"

// duplicateOr übersetzt eine verletzte UNIQUE-Bedingung in domain.ErrDuplicate und lässt jeden
// anderen Fehler unverändert durch. Der Name der Bedingung bleibt für das Log erhalten.
//
// Jede Schreibmethode, die einen eindeutigen Wert aus einer Eingabe setzt, gibt ihren Fehler
// hierdurch zurück. Sonst wird aus „Name schon vergeben“ ein Serverfehler.
func duplicateOr(err error) error {
	var pqErr *pq.Error
	if errors.As(err, &pqErr) && pqErr.Code == pgUniqueViolation {
		return fmt.Errorf("%w (%s)", domain.ErrDuplicate, pqErr.Constraint)
	}
	return err
}
