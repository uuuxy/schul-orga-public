// mock_notifier.go – Testattrappe des Notifiers.
package mail

// MockNotifier nimmt Mails in Tests entgegen.
type MockNotifier struct {
	SendenFunc func(an string, n Nachricht) error
}

func (m *MockNotifier) Senden(an string, n Nachricht) error {
	if m.SendenFunc != nil {
		return m.SendenFunc(an, n)
	}
	return nil
}
