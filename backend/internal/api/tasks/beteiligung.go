// beteiligung.go – Stellen an einem Antrag beteiligen: nach den Regeln beim Einreichen, weitere
// Stellen über „Stellen beteiligen“. Beide nehmen denselben Weg: NeueBeteiligung baut die
// Anfrage, der Store speichert sie, leitet den Stand ab und schreibt das Ereignis, aus dem der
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

// beteiligteAmAnfang nennt die Stellen, die ein neuer Antrag von Anfang an braucht, nach den
// Regeln seiner Kategorie (Einstellungen, Kategorien), dazu die Presse, wenn die Lehrkraft es
// ankreuzt. Eine Stelle ohne Adresse fällt weg, statt den Antrag auf niemanden warten zu lassen.
func (h *Handler) beteiligteAmAnfang(ctx context.Context, task domain.Task) ([]domain.TaskApproval, error) {
	stellen, err := h.store.StellenFuerKategorie(ctx, task.Category)
	if err != nil {
		return nil, err
	}
	if presse := h.presse(ctx, task.Details); presse != nil &&
		!slices.ContainsFunc(stellen, func(s domain.Department) bool { return s.ID == presse.ID }) {
		stellen = append(stellen, *presse)
	}
	beteiligte := []domain.TaskApproval{}
	for _, stelle := range stellen {
		gefragt := []domain.Department{stelle}
		if stelle.ID == domain.StelleZweigleitung {
			gefragt = h.zweigleitungen(ctx, stelle, task.Class)
		}
		for _, s := range gefragt {
			b, err := h.Beteiligung(0, s)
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
func (h *Handler) presse(ctx context.Context, details string) *domain.Department {
	if !presseGewuenscht(details) {
		return nil
	}
	stelle, err := h.store.GetDepartmentByID(ctx, domain.StellePresse)
	if err != nil {
		slog.Error("Stelle für die Presse nicht geladen", "error", err)
	}
	return stelle
}

// presseNachholen beteiligt die Presse, wenn erst eine Änderung sie ankreuzt.
func (h *Handler) presseNachholen(ctx context.Context, alt, neu domain.Task, wer string) {
	presse := h.presse(ctx, neu.Details)
	if presse == nil || presseGewuenscht(alt.Details) ||
		slices.ContainsFunc(alt.Approvals, func(b domain.TaskApproval) bool { return b.Role == presse.Rolle() }) {
		return
	}
	b, err := h.Beteiligung(alt.ID, *presse)
	if err == nil {
		err = h.store.CreateTaskApproval(ctx, b, wer)
	}
	if err != nil {
		slog.Warn("Presse nicht beteiligt", "task_id", alt.ID, "error", err)
	}
}
