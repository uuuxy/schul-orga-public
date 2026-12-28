package store

import (
	"context"

	"schul-orga/backend/internal/domain"
)

// AnhangMock bündelt die Attrappen für hochgeladene Dateien (eingebettet im MockStore).
type AnhangMock struct {
	CreateAttachmentFunc func(ctx context.Context, attachment domain.Attachment) (int, error)
	Wartende             int // hochgeladen, aber noch ohne Antrag
}

func (m *AnhangMock) CreateAttachment(ctx context.Context, attachment domain.Attachment) (int, error) {
	if m.CreateAttachmentFunc != nil {
		return m.CreateAttachmentFunc(ctx, attachment)
	}
	return 1, nil
}

func (m *AnhangMock) WartendeAnhaenge(context.Context, string) (int, error) { return m.Wartende, nil }
