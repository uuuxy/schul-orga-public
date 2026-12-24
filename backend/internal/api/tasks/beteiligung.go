// beteiligung.go – Stellen an einem Antrag beteiligen: nach den Regeln beim Einreichen und wenn sich
// der Antrag ändert, weitere über „Stellen beteiligen“. Alle nehmen denselben Weg: Beteiligung baut
// die Anfrage, der Store speichert sie, leitet den Stand ab und schreibt das Ereignis, aus dem der
// Melder die Mail macht (melder.go).
package tasks

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"slices"
	"time"

	"schul-orga/backend/internal/domain"
)

// ErrStelleOhneAdresse: Die Stelle hat keine Adresse (Einstellungen → Abteilungen).
var ErrStelleOhneAdresse = errors.New("office without an address")

// Beteiligung baut die Anfrage an eine Stelle oder die Leitung eines Zweigs, mit Person und
// Vertretung, gültig für APPROVAL_TOKEN_TTL. Den Link bekommt sie mit ihrer Anfrage-Mail
// (meldung_mail.go). Ohne Adresse: ErrStelleOhneAdresse.
func (h *Handler) Beteiligung(taskID int, s domain.Department) (domain.TaskApproval, error) {
	if s.ManagerEmail == "" {
		return domain.TaskApproval{}, ErrStelleOhneAdresse
	}
	jetzt := time.Now()
	a := domain.TaskApproval{
		TaskID:     taskID,
		Role:       s.Rolle(),
		Email:      s.ManagerEmail,
		Vertretung: s.Vertretung,
		Status:     domain.StatusPendingApproval,
		CreatedAt:  jetzt,
	}
	if s.ZurKenntnis {
		a.Status = domain.StatusNotified
	}
	if ttl := h.config.Security.ApprovalTokenTTL; ttl > 0 {
		ablauf := jetzt.Add(ttl)
		a.ExpiresAt = &ablauf
	}
	return a, nil
}

// beteiligteAmAnfang nennt die Stellen, die ein Antrag von Anfang an braucht, nach den Regeln seiner
// Kategorie (Einstellungen, Kategorien), dazu die Presse, wenn die Lehrkraft es ankreuzt. Eine
// Stelle ohne Adresse fällt weg, statt den Antrag auf niemanden warten zu lassen. Lässt sich eine
// Stelle nicht laden, ist das ein Fehler: Sonst würde jemand anderes gefragt oder niemand.
func (h *Handler) beteiligteAmAnfang(ctx context.Context, task domain.Task) ([]domain.TaskApproval, error) {
	stellen, err := h.store.StellenFuerKategorie(ctx, task.Category)
	if err != nil {
		return nil, err
	}
	presse, err := h.presse(ctx, task.Details)
	if err != nil {
		return nil, err
	}
	if presse != nil && !slices.ContainsFunc(stellen, func(s domain.Department) bool { return s.ID == presse.ID }) {
		stellen = append(stellen, *presse)
	}
	beteiligte := []domain.TaskApproval{}
	for _, stelle := range stellen {
		gefragt := []domain.Department{stelle}
		if stelle.ID == domain.StelleZweigleitung {
			if gefragt, err = h.zweigleitungen(ctx, stelle, task.Class); err != nil {
				return nil, err
			}
		}
		for _, s := range gefragt {
			b, err := h.Beteiligung(task.ID, s)
			if err != nil {
				slog.Warn("Stelle ohne Adresse, nicht beteiligt", "stelle", s.Name, "kategorie", task.Category)
				continue
			}
			beteiligte = append(beteiligte, b)
		}
	}
	return beteiligte, nil
}

// presseGewuenscht: „Presse informieren“ ist angekreuzt (Veranstaltung).
func presseGewuenscht(details string) bool {
	var angaben struct {
		Presse bool `json:"press_needed"`
	}
	return json.Unmarshal([]byte(details), &angaben) == nil && angaben.Presse
}

// presse gibt die Stelle für Presse und Öffentlichkeit, wenn sie gewünscht ist, sonst nil.
func (h *Handler) presse(ctx context.Context, details string) (*domain.Department, error) {
	if !presseGewuenscht(details) {
		return nil, nil
	}
	return h.store.GetDepartmentByID(ctx, domain.StellePresse)
}

// stellenwechsel: Ändern sich die Klasse oder „Presse informieren“, braucht der Antrag andere Stellen.
func (h *Handler) stellenwechsel(ctx context.Context, alt, neu domain.Task) (domain.Stellenwechsel, error) {
	vorher, err := h.beteiligteAmAnfang(ctx, alt)
	if err != nil {
		return domain.Stellenwechsel{}, err
	}
	nachher, err := h.beteiligteAmAnfang(ctx, neu)
	return domain.WechselZwischen(vorher, nachher, alt.Approvals), err
}
