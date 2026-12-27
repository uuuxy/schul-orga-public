package store

import (
	"context"
	"time"

	"schul-orga/backend/internal/domain"
)

// PlanungsjahrMock bündelt die Attrappen für Klassen, Kurse, Abfrage und Veröffentlichung (über
// PlanungMock im MockStore).
type PlanungsjahrMock struct {
	GetKlassenFunc               func(ctx context.Context, schoolYear string) ([]domain.Class, error)
	GetKlassengruppenFunc        func(ctx context.Context, schoolYear string) ([]domain.Klassengruppe, error)
	SetzeKlassenzahlFunc         func(ctx context.Context, schoolYear string, k domain.Klassenzahl, trotzdem bool) error
	UebernimmKlassenvorlageFunc  func(ctx context.Context, schoolYear string) error
	GetKursjahrgaengeFunc        func(ctx context.Context, schoolYear string) ([]domain.Kursjahrgang, error)
	SetzeKurseFunc               func(ctx context.Context, schoolYear string, j domain.Kursjahrgang, trotzdem bool) error
	SchreibeKlassenFortFunc      func(ctx context.Context, von, nach string, mitZuteilungen bool) (domain.Fortschreibung, error)
	StarteAbfrageFunc            func(ctx context.Context, schoolYear string, frist time.Time) error
	OeffneAbfrageFunc            func(ctx context.Context, schoolYear string, frist time.Time) error
	BeendeAbfrageFunc            func(ctx context.Context, schoolYear string) error
	GetAbfrageFunc               func(ctx context.Context, schoolYear string) (domain.Abfrage, error)
	VeroeffentlicheFunc          func(ctx context.Context, schoolYear string) error
	NimmZurueckFunc              func(ctx context.Context, schoolYear string) error
	VeroeffentlichtAmFunc        func(ctx context.Context, schoolYear string) (*time.Time, error)
	GetVeroeffentlichtesJahrFunc func(ctx context.Context) (string, error)
}

func (m *PlanungsjahrMock) GetKlassen(ctx context.Context, schoolYear string) ([]domain.Class, error) {
	if m.GetKlassenFunc != nil {
		return m.GetKlassenFunc(ctx, schoolYear)
	}
	return []domain.Class{}, nil
}

func (m *PlanungsjahrMock) GetKlassengruppen(ctx context.Context, schoolYear string) ([]domain.Klassengruppe, error) {
	if m.GetKlassengruppenFunc != nil {
		return m.GetKlassengruppenFunc(ctx, schoolYear)
	}
	return []domain.Klassengruppe{}, nil
}

func (m *PlanungsjahrMock) SetzeKlassenzahl(ctx context.Context, schoolYear string, k domain.Klassenzahl, trotzdem bool) error {
	if m.SetzeKlassenzahlFunc != nil {
		return m.SetzeKlassenzahlFunc(ctx, schoolYear, k, trotzdem)
	}
	return nil
}

func (m *PlanungsjahrMock) UebernimmKlassenvorlage(ctx context.Context, schoolYear string) error {
	if m.UebernimmKlassenvorlageFunc != nil {
		return m.UebernimmKlassenvorlageFunc(ctx, schoolYear)
	}
	return nil
}

func (m *PlanungsjahrMock) GetKursjahrgaenge(ctx context.Context, schoolYear string) ([]domain.Kursjahrgang, error) {
	if m.GetKursjahrgaengeFunc != nil {
		return m.GetKursjahrgaengeFunc(ctx, schoolYear)
	}
	return []domain.Kursjahrgang{}, nil
}

func (m *PlanungsjahrMock) SetzeKurse(ctx context.Context, schoolYear string, j domain.Kursjahrgang, trotzdem bool) error {
	if m.SetzeKurseFunc != nil {
		return m.SetzeKurseFunc(ctx, schoolYear, j, trotzdem)
	}
	return nil
}

func (m *PlanungsjahrMock) SchreibeKlassenFort(ctx context.Context, von, nach string, mitZuteilungen bool) (domain.Fortschreibung, error) {
	if m.SchreibeKlassenFortFunc != nil {
		return m.SchreibeKlassenFortFunc(ctx, von, nach, mitZuteilungen)
	}
	return domain.Fortschreibung{SchoolYear: nach}, nil
}

func (m *PlanungsjahrMock) StarteAbfrage(ctx context.Context, schoolYear string, frist time.Time) error {
	if m.StarteAbfrageFunc != nil {
		return m.StarteAbfrageFunc(ctx, schoolYear, frist)
	}
	return nil
}

func (m *PlanungsjahrMock) OeffneAbfrage(ctx context.Context, schoolYear string, frist time.Time) error {
	if m.OeffneAbfrageFunc != nil {
		return m.OeffneAbfrageFunc(ctx, schoolYear, frist)
	}
	return nil
}

func (m *PlanungsjahrMock) BeendeAbfrage(ctx context.Context, schoolYear string) error {
	if m.BeendeAbfrageFunc != nil {
		return m.BeendeAbfrageFunc(ctx, schoolYear)
	}
	return nil
}

func (m *PlanungsjahrMock) GetAbfrage(ctx context.Context, schoolYear string) (domain.Abfrage, error) {
	if m.GetAbfrageFunc != nil {
		return m.GetAbfrageFunc(ctx, schoolYear)
	}
	return domain.Abfrage{SchoolYear: schoolYear}, nil
}

func (m *PlanungsjahrMock) GetPlanungsjahr(_ context.Context, laufendes string) (string, error) {
	return laufendes, nil
}

func (m *PlanungsjahrMock) Veroeffentliche(ctx context.Context, schoolYear string) error {
	if m.VeroeffentlicheFunc != nil {
		return m.VeroeffentlicheFunc(ctx, schoolYear)
	}
	return nil
}

func (m *PlanungsjahrMock) NimmZurueck(ctx context.Context, schoolYear string) error {
	if m.NimmZurueckFunc != nil {
		return m.NimmZurueckFunc(ctx, schoolYear)
	}
	return nil
}

func (m *PlanungsjahrMock) VeroeffentlichtAm(ctx context.Context, schoolYear string) (*time.Time, error) {
	if m.VeroeffentlichtAmFunc != nil {
		return m.VeroeffentlichtAmFunc(ctx, schoolYear)
	}
	return nil, nil
}

func (m *PlanungsjahrMock) GetVeroeffentlichtesJahr(ctx context.Context) (string, error) {
	if m.GetVeroeffentlichtesJahrFunc != nil {
		return m.GetVeroeffentlichtesJahrFunc(ctx)
	}
	return "", nil
}
