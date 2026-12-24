// approval_rules.go – Welche Zweigleitungen einen Antrag bekommen, nach seinen Klassen
// (domain.ZweigeDerKlassen).
package tasks

import (
	"context"
	"log/slog"
	"slices"
	"strings"

	"schul-orga/backend/internal/domain"
)

// zweigleitungen nennt jeden Zweig der Klassen mit einer Adresse (Einstellungen → Abteilungen), wer
// mehrere leitet, wird einmal gefragt. Sonst gilt die Adresse der Stelle Zweigleitung selbst, zuletzt
// die erste aus ADMIN_EMAILS, damit kein Antrag auf niemanden wartet.
func (h *Handler) zweigleitungen(ctx context.Context, stelle domain.Department, klassen string) ([]domain.Department, error) {
	var gefragt []domain.Department
	for _, id := range domain.ZweigeDerKlassen(klassen) {
		zweig, err := h.store.GetDepartmentByID(ctx, id)
		if err != nil {
			return nil, err
		}
		if zweig == nil || zweig.ManagerEmail == "" {
			continue
		}
		schonDabei := func(d domain.Department) bool { return strings.EqualFold(d.ManagerEmail, zweig.ManagerEmail) }
		if !slices.ContainsFunc(gefragt, schonDabei) {
			gefragt = append(gefragt, *zweig)
		}
	}
	if len(gefragt) > 0 {
		return gefragt, nil
	}
	if stelle.ManagerEmail == "" && len(h.config.Email.AdminEmails) > 0 {
		slog.Warn("Keine Zweigleitung mit Adresse, nehme die erste Adminadresse", "klassen", klassen)
		stelle.ManagerEmail = h.config.Email.AdminEmails[0]
	}
	return []domain.Department{stelle}, nil
}
