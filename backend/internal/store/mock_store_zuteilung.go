package store

import (
	"context"

	"schul-orga/backend/internal/domain"
)

// PlanungMock bündelt die Attrappen der Planung, die nicht mehr in mock_store.go passen
// (Hausregel Dateigröße). MockStore bettet sie ein.
type PlanungMock struct {
	ZuteilungMock
	StundenMock
	PlanungsjahrMock
}

// ZuteilungMock bündelt die Attrappen für Zuteilungen (über PlanungMock im MockStore). Tests
// setzen die Felder direkt: mock.SaveZuteilungFunc = func(…) {…}.
type ZuteilungMock struct {
	GetZuteilungenFunc  func(ctx context.Context, schoolYear string) ([]domain.Zuteilung, error)
	SaveZuteilungFunc   func(ctx context.Context, z domain.Zuteilung) (domain.Zuteilung, error)
	DeleteZuteilungFunc func(ctx context.Context, id int) (domain.Zuteilung, error)
	// Uebernommen: die Zuteilungen des zuletzt übernommenen Vorschlags.
	Uebernommen []domain.Zuteilung
}

func (m *ZuteilungMock) VorschlagUebernehmen(_ context.Context, _ string, zuteilungen []domain.Zuteilung) error {
	m.Uebernommen = zuteilungen
	return nil
}

func (m *ZuteilungMock) GetZuteilungen(ctx context.Context, schoolYear string) ([]domain.Zuteilung, error) {
	if m.GetZuteilungenFunc != nil {
		return m.GetZuteilungenFunc(ctx, schoolYear)
	}
	return []domain.Zuteilung{}, nil
}

func (m *ZuteilungMock) SaveZuteilung(ctx context.Context, z domain.Zuteilung) (domain.Zuteilung, error) {
	if m.SaveZuteilungFunc != nil {
		return m.SaveZuteilungFunc(ctx, z)
	}
	z.ID = 1
	return z, nil
}

func (m *ZuteilungMock) DeleteZuteilung(ctx context.Context, id int) (domain.Zuteilung, error) {
	if m.DeleteZuteilungFunc != nil {
		return m.DeleteZuteilungFunc(ctx, id)
	}
	return domain.Zuteilung{ID: id}, nil
}
