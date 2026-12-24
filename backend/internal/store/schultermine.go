// schultermine.go – Die Termine der Anträge: Schultermine für „Mein Zweig“ und „Termine nach Zweig“,
// alle für den Kalender der Schulleitung.
package store

import (
	"context"
	"encoding/json"
	"fmt"

	"schul-orga/backend/internal/domain"

	"github.com/lib/pq"
)

// Schultermine gibt die Anträge der Kategorien mit Schulterminen (Einstellungen → Kategorien) im
// Zeitraum, nach dem Datum: genehmigte, auch wenn sie schon im Archiv liegen, und noch nicht
// entschiedene. Abgelehntes und Zurückgezogenes findet nicht statt. von und bis wie 2026-12-31,
// ohne bis gibt es kein Ende.
func (s *Store) Schultermine(ctx context.Context, von, bis string) ([]domain.Schultermin, error) {
	return s.termine(ctx, true, von, bis)
}

// Termine gibt dasselbe aus allen Kategorien.
func (s *Store) Termine(ctx context.Context, von, bis string) ([]domain.Schultermin, error) {
	return s.termine(ctx, false, von, bis)
}

func (s *Store) termine(ctx context.Context, nurSchultermine bool, von, bis string) ([]domain.Schultermin, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, title, category, COALESCE(class, ''), due_date, status, COALESCE(teacher_code, ''), COALESCE(details, '')
		FROM tasks
		WHERE (NOT $5 OR category IN (SELECT name FROM categories WHERE schultermin))
		  AND due_date >= $1::date AND ($2::text = '' OR due_date < NULLIF($2::text, '')::date + 1)
		  AND (status = $3 OR (archived_at IS NULL AND status = ANY($4)))
		ORDER BY due_date, title, id`,
		von, bis, domain.StatusApproved, pq.Array(domain.VorDerEntscheidung), nurSchultermine)
	if err != nil {
		return nil, fmt.Errorf("Termine failed: %w", err)
	}
	defer rows.Close()
	termine := []domain.Schultermin{}
	for rows.Next() {
		var t domain.Schultermin
		var details string
		if err := rows.Scan(&t.ID, &t.Title, &t.Category, &t.Class, &t.DueDate, &t.Status, &t.TeacherCode, &details); err != nil {
			return nil, fmt.Errorf("Termine failed: %w", err)
		}
		if t.Class == domain.KlasseGanzeSchule {
			t.Class = ""
		}
		t.Begleitung = begleitungAus(details)
		t.Zweige = domain.ZweigeDerKlassen(t.Class)
		termine = append(termine, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("Termine failed: %w", err)
	}
	return termine, nil
}

// begleitungAus liest die Begleitung aus den Angaben des Formulars (Tagesexkursion, Veranstaltung).
func begleitungAus(details string) string {
	var d struct {
		Begleitung string `json:"companions"`
	}
	if json.Unmarshal([]byte(details), &d) != nil {
		return "" // andere Antragsarten kennen das Feld nicht
	}
	return d.Begleitung
}
