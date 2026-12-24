package store

import (
	"context"
	"maps"
	"slices"
	"testing"
	"time"

	"schul-orga/backend/internal/domain"
)

// „Heute“ ist ein Tag: Ein Termin am nächsten Tag gehört nicht dazu.
func TestGetTasksPaginated_Zeitraum(t *testing.T) {
	s := NewTestStore(t)
	tag := func(datum string) time.Time {
		d, err := time.Parse(time.DateOnly, datum)
		pruefe(t, err)
		return d
	}
	antragMitStatus(t, s, domain.StatusOpen, tag("2027-03-01"))
	heute := antragMitStatus(t, s, domain.StatusOpen, tag("2027-03-02"))
	antragMitStatus(t, s, domain.StatusOpen, tag("2027-03-03"))

	liste, err := s.GetTasksPaginated(context.Background(), domain.TaskFilter{DateFrom: "2027-03-02", DateTo: "2027-03-02"}, 1, 20)
	pruefe(t, err)
	if len(liste.Data) != 1 || liste.Data[0].ID != heute {
		t.Errorf("am 2. März: %+v, erwartet nur %d", liste.Data, heute)
	}
}

// Die Suche findet Wortanfänge aus Titel, Kürzel, Klasse und E-Mail; alle Wörter müssen passen.
func TestGetTasksPaginated_Suche(t *testing.T) {
	s := NewTestStore(t)
	id := antragMitStatus(t, s, domain.StatusApproved, time.Now())
	for suche, gefunden := range map[string]bool{
		"antr": true, "LK 7a": true, "lehrkraft@schule": true, "Antrag 7b": false, "' & |": true,
	} {
		liste, err := s.GetTasksPaginated(context.Background(), domain.TaskFilter{SearchQuery: suche}, 1, 20)
		pruefe(t, err)
		if got := len(liste.Data) == 1 && liste.Data[0].ID == id; got != gefunden {
			t.Errorf("%q: gefunden %v, erwartet %v", suche, got, gefunden)
		}
	}
}

// Laufendes und Archiv kommen aus derselben Abfrage, mit denselben Filtern; die Zahlen am Filter
// zählen beide getrennt.
func TestGetTasksPaginated_Archiv(t *testing.T) {
	s := NewTestStore(t)
	ctx := context.Background()
	termin := time.Now()
	offen := antragMitStatus(t, s, domain.StatusOpen, termin)
	genehmigt := antragMitStatus(t, s, domain.StatusApproved, termin)
	archiviert := antragMitStatus(t, s, domain.StatusApproved, termin)
	if ok, err := s.ArchiveTask(ctx, archiviert); !ok || err != nil {
		t.Fatalf("ArchiveTask: %v, %v", ok, err)
	}

	for _, f := range []struct {
		filter   domain.TaskFilter
		erwartet []int
	}{
		{domain.TaskFilter{SortBy: "created_at", SortOrder: "asc"}, []int{offen, genehmigt}},
		{domain.TaskFilter{Status: domain.StatusApproved}, []int{genehmigt}},
		{domain.TaskFilter{Archiv: true}, []int{archiviert}},
		{domain.TaskFilter{Archiv: true, SearchQuery: "Antrag"}, []int{archiviert}},
		{domain.TaskFilter{Archiv: true, SearchQuery: "Elternabend"}, []int{}},
	} {
		liste, err := s.GetTasksPaginated(ctx, f.filter, 1, 20)
		if err != nil {
			t.Fatal(err)
		}
		ids := []int{}
		for _, a := range liste.Data {
			ids = append(ids, a.ID)
		}
		if !slices.Equal(ids, f.erwartet) || liste.Meta.TotalItems != len(f.erwartet) {
			t.Errorf("%+v: %v (gesamt %d), erwartet %v", f.filter, ids, liste.Meta.TotalItems, f.erwartet)
		}
	}

	zahlen, err := s.GetTaskCounts(ctx)
	if err != nil {
		t.Fatal(err)
	}
	erwartet := map[string]int{"All": 2, "Archiv": 1, "Open": 1, "PendingApproval": 0, "Approved": 1, "Rejected": 0}
	if !maps.Equal(zahlen, erwartet) {
		t.Errorf("GetTaskCounts = %v, erwartet %v", zahlen, erwartet)
	}
}
