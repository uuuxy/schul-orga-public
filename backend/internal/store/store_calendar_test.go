package store

import (
	"context"
	"slices"
	"testing"

	"schul-orga/backend/internal/domain"
)

// Der Schulkalender erfährt jeden genehmigten Schultermin genau einmal, auch wenn er schon im
// Archiv liegt, und jede Absage danach. Bis 24.12.2026 fragte der Export nie, was er schon
// verschickt hatte, und überging Archiviertes.
func TestSchultermineFuerExport(t *testing.T) {
	s := NewTestStore(t)
	ctx := context.Background()
	export := func(schritt string, erwartet ...int) {
		t.Helper()
		antraege, err := s.SchultermineFuerExport(ctx)
		pruefe(t, err)
		ids := []int{}
		for _, a := range antraege {
			ids = append(ids, a.ID)
		}
		if !slices.Equal(ids, erwartet) {
			t.Errorf("%s: %v, erwartet %v", schritt, ids, erwartet)
		}
		pruefe(t, s.MerkeExport(ctx, ids))
	}
	entscheide := func(id int, status domain.TaskStatus) {
		t.Helper()
		pruefe(t, s.UpdateTaskStatus(ctx, id, standVon(t, s, id), status, "", "leitung@schule.test"))
	}

	ausflug, konzert := antragIn(t, s, "Tagesexkursion"), antragIn(t, s, "Veranstaltung")
	raum := antragIn(t, s, "Raumänderung")
	export("noch nichts entschieden")
	entscheide(ausflug, domain.StatusApproved)
	entscheide(konzert, domain.StatusApproved)
	entscheide(raum, domain.StatusApproved)
	if _, err := s.ArchiveTask(ctx, konzert); err != nil {
		t.Fatal(err)
	}
	export("genehmigt, einer im Archiv", ausflug, konzert)
	export("schon verschickt")

	entscheide(ausflug, domain.StatusRejected)
	export("doch abgelehnt", ausflug)
	export("Absage schon verschickt")
	entscheide(ausflug, domain.StatusApproved)
	export("doch genehmigt", ausflug)

	entscheide(ausflug, domain.StatusOpen)
	export("wieder geöffnet", ausflug)
	entscheide(ausflug, domain.StatusApproved)
	export("neu genehmigt", ausflug)
}
