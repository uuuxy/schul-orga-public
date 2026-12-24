package store

import (
	"errors"
	"testing"

	"github.com/lib/pq"

	"schul-orga/backend/internal/domain"
)

func TestDuplicateOr(t *testing.T) {
	doppelt := duplicateOr(&pq.Error{Code: pgUniqueViolation, Constraint: "idx_categories_name"})
	if !errors.Is(doppelt, domain.ErrDuplicate) {
		t.Fatalf("unique_violation muss domain.ErrDuplicate sein, war %v", doppelt)
	}
	if got := doppelt.Error(); got != "value already taken (idx_categories_name)" {
		t.Errorf("der Name der Bedingung gehört in die Meldung, war %q", got)
	}

	anderer := &pq.Error{Code: "23503"} // foreign_key_violation
	if duplicateOr(anderer) != error(anderer) {
		t.Error("andere Postgres-Fehler müssen unverändert durchgehen")
	}
	if duplicateOr(nil) != nil {
		t.Error("nil bleibt nil")
	}
}
