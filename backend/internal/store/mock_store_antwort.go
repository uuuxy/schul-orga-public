package store

import (
	"context"

	"schul-orga/backend/internal/domain"
)

// AntwortMock bündelt die Attrappen für Link und Antwort der Stellen, „Meine Freigaben“ und die
// Schultermine nach Zweig (eingebettet im MockStore).
type AntwortMock struct {
	GetApprovalByTokenFunc    func(ctx context.Context, token string) (*domain.TaskApproval, error)
	MeineFreigabenFunc        func(ctx context.Context, email string, limit int) ([]domain.Freigabe, error)
	AntwortZurBeteiligungFunc func(ctx context.Context, beteiligungID int, status domain.TaskStatus, comment, wer string) error
	SchultermineFunc          func(ctx context.Context, von, bis string) ([]domain.Schultermin, error)
}

func (m *AntwortMock) GetApprovalByToken(ctx context.Context, token string) (*domain.TaskApproval, error) {
	if m.GetApprovalByTokenFunc != nil {
		return m.GetApprovalByTokenFunc(ctx, token)
	}
	return &domain.TaskApproval{}, nil
}

func (m *AntwortMock) MeineFreigaben(ctx context.Context, email string, limit int) ([]domain.Freigabe, error) {
	if m.MeineFreigabenFunc != nil {
		return m.MeineFreigabenFunc(ctx, email, limit)
	}
	return nil, nil
}

func (m *AntwortMock) AntwortZurBeteiligung(ctx context.Context, beteiligungID int, status domain.TaskStatus, comment, wer string) error {
	if m.AntwortZurBeteiligungFunc != nil {
		return m.AntwortZurBeteiligungFunc(ctx, beteiligungID, status, comment, wer)
	}
	return nil
}

func (m *AntwortMock) Schultermine(ctx context.Context, von, bis string) ([]domain.Schultermin, error) {
	if m.SchultermineFunc != nil {
		return m.SchultermineFunc(ctx, von, bis)
	}
	return nil, nil
}

// Termine: Die Handler reichen nur durch; geprüft ist die Abfrage in schultermine_test.go.
func (m *AntwortMock) Termine(context.Context, string, string) ([]domain.Schultermin, error) {
	return nil, nil
}
