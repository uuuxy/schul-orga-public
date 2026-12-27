package store

import "context"

// KommentarMock bündelt die Attrappen für Kommentare und interne Notizen (eingebettet im
// MockStore). Kommentare stehen im Verlauf für alle Beteiligten, Notizen bleiben bei der
// Schulleitung.
type KommentarMock struct {
	UpdateTaskNotesFunc    func(ctx context.Context, id int, vorher, notes string) error
	KommentarSchreibenFunc func(ctx context.Context, taskID int, stelle, text, wer string) error
}

func (m *KommentarMock) UpdateTaskNotes(ctx context.Context, id int, vorher, notes string) error {
	if m.UpdateTaskNotesFunc != nil {
		return m.UpdateTaskNotesFunc(ctx, id, vorher, notes)
	}
	return nil
}

func (m *KommentarMock) KommentarSchreiben(ctx context.Context, taskID int, stelle, text, wer string) error {
	if m.KommentarSchreibenFunc != nil {
		return m.KommentarSchreibenFunc(ctx, taskID, stelle, text, wer)
	}
	return nil
}
