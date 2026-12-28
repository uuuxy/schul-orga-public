package store

import (
	"context"

	"schul-orga/backend/internal/domain"
)

// MeldungMock bündelt die Attrappen für die offenen Meldungen, die Links, die mit einer Mail
// entstehen, und den Versand (eingebettet im MockStore).
type MeldungMock struct {
	Stau                  domain.Mailstau
	OffeneMeldungenFunc   func(ctx context.Context, limit int) ([]domain.Protokolleintrag, error)
	GemeldetFunc          func(ctx context.Context, nr int64) error
	AnfrageLinkSetzenFunc func(ctx context.Context, beteiligungID int, token string) error
	StatusLinkSetzenFunc  func(ctx context.Context, taskID int, token string) error
}

func (m *MeldungMock) Mailstau(context.Context) (domain.Mailstau, error) { return m.Stau, nil }

func (m *MeldungMock) OffeneMeldungen(ctx context.Context, limit int) ([]domain.Protokolleintrag, error) {
	if m.OffeneMeldungenFunc != nil {
		return m.OffeneMeldungenFunc(ctx, limit)
	}
	return nil, nil
}

func (m *MeldungMock) Gemeldet(ctx context.Context, nr int64) error {
	if m.GemeldetFunc != nil {
		return m.GemeldetFunc(ctx, nr)
	}
	return nil
}

func (m *MeldungMock) AnfrageLinkSetzen(ctx context.Context, beteiligungID int, token string) error {
	if m.AnfrageLinkSetzenFunc != nil {
		return m.AnfrageLinkSetzenFunc(ctx, beteiligungID, token)
	}
	return nil
}

func (m *MeldungMock) StatusLinkSetzen(ctx context.Context, taskID int, token string) error {
	if m.StatusLinkSetzenFunc != nil {
		return m.StatusLinkSetzenFunc(ctx, taskID, token)
	}
	return nil
}
