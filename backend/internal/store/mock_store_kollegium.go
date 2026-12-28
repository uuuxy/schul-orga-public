package store

import (
	"context"
	"database/sql"
	"strings"

	"schul-orga/backend/internal/domain"
)

// KollegiumMock: das Kollegium als Liste im Speicher. Tests füllen Lehrkraefte und lesen danach, was
// sich geändert hat; Fehler lässt jede Abfrage scheitern.
type KollegiumMock struct {
	Lehrkraefte  []domain.Lehrkraft
	MeineFaecher []string
	Importiert   []domain.Fachzuordnung
	Fehler       error
}

func (m *KollegiumMock) GetLehrkraefte(context.Context) ([]domain.Lehrkraft, error) {
	return m.Lehrkraefte, m.Fehler
}

func (m *KollegiumMock) finde(passt func(domain.Lehrkraft) bool) (domain.Lehrkraft, error) {
	if m.Fehler != nil {
		return domain.Lehrkraft{}, m.Fehler
	}
	for _, l := range m.Lehrkraefte {
		if passt(l) {
			return l, nil
		}
	}
	return domain.Lehrkraft{}, sql.ErrNoRows
}

func (m *KollegiumMock) GetLehrkraft(_ context.Context, email string) (domain.Lehrkraft, error) {
	return m.finde(func(l domain.Lehrkraft) bool { return strings.EqualFold(l.Email, email) })
}

func (m *KollegiumMock) GetLehrkraftNachKuerzel(_ context.Context, kuerzel string) (domain.Lehrkraft, error) {
	return m.finde(func(l domain.Lehrkraft) bool { return l.Kuerzel == kuerzel })
}

func (m *KollegiumMock) HatZugang(ctx context.Context, email string) (bool, error) {
	_, err := m.GetLehrkraft(ctx, email)
	return err == nil, m.Fehler
}

func (m *KollegiumMock) SaveLehrkraft(_ context.Context, l domain.Lehrkraft) error {
	if m.Fehler == nil {
		m.Lehrkraefte = append(m.Lehrkraefte, l)
	}
	return m.Fehler
}

func (m *KollegiumMock) DeleteLehrkraft(_ context.Context, id int) error {
	for i, l := range m.Lehrkraefte {
		if l.ID == id {
			m.Lehrkraefte = append(m.Lehrkraefte[:i:i], m.Lehrkraefte[i+1:]...)
			return m.Fehler
		}
	}
	return sql.ErrNoRows
}

func (m *KollegiumMock) LehrkraefteAbgleichen(_ context.Context, liste []domain.Lehrkraft) (domain.Kollegiumsabgleich, error) {
	abgleich := domain.VergleicheKollegium(m.Lehrkraefte, liste)
	m.Lehrkraefte = liste
	return abgleich, m.Fehler
}

func (m *KollegiumMock) LoescheEntfernte(context.Context, int) (int64, error) { return 0, m.Fehler }

func (m *KollegiumMock) GetMeineFaecher(context.Context, int) ([]domain.Subject, error) {
	faecher := make([]domain.Subject, len(m.MeineFaecher))
	for i, id := range m.MeineFaecher {
		faecher[i] = domain.Subject{ID: id, Name: id}
	}
	return faecher, m.Fehler
}

func (m *KollegiumMock) SetzeMeineFaecher(_ context.Context, _ int, faecher []string) error {
	m.MeineFaecher = faecher
	return m.Fehler
}

func (m *KollegiumMock) FaecherImportieren(_ context.Context, liste []domain.Fachzuordnung) ([]string, error) {
	m.Importiert = liste
	return []string{"NEU"}, m.Fehler
}
