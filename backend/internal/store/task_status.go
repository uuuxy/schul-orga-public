// task_status.go – Statuswechsel von Anträgen: Die Schulleitung entscheidet oder öffnet wieder, die
// Lehrkraft zieht zurück.
//
// Eine Stelle ändert den Status und schreibt den Verlauf (statusSetzen). Einzeln und gesammelt
// rufen sie auf und unterscheiden sich nur darin, was sie aus „nichts geändert“ machen: Einzeln
// ist das ein Fehler mit Grund, gesammelt stehen die Anträge in der Antwort. Wer entscheidet, sagt
// dazu, wie der Antrag dabei aussah: Hat inzwischen jemand anderes entschieden, bleibt es dabei.
// Einen zurückgezogenen Antrag ändert niemand mehr.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/lib/pq"

	"schul-orga/backend/internal/domain"
)

// buildStatusUpdateFields: wann entschieden wurde und mit welcher Begründung abgelehnt; wieder geöffnet ist beides leer.
func buildStatusUpdateFields(status domain.TaskStatus, reason string) (interface{}, interface{}) {
	trimmedReason := strings.TrimSpace(reason)

	var decision interface{}
	if status == domain.StatusOpen {
		decision = nil
	} else {
		decision = time.Now().UTC()
	}

	var rejection interface{}
	if status == domain.StatusRejected && trimmedReason != "" {
		rejection = trimmedReason
	} else {
		rejection = nil
	}

	return decision, rejection
}

// UpdateTaskStatus ändert den Status eines Antrags. bisher ist der Stand, den wer dabei vor sich
// hatte. Bleibt er unverändert, sagt der Fehler warum (hindernis). wer: die Schulleitung, beim
// Zurückziehen die Lehrkraft; dass sie das darf, prüft die Schnittstelle (domain.RechteAmAntrag).
func (s *Store) UpdateTaskStatus(ctx context.Context, id int, bisher, status domain.TaskStatus, reason, wer string) error {
	hindernisse, err := s.statusSetzen(ctx, map[int]domain.TaskStatus{id: bisher}, status, reason, wer)
	if err == nil {
		err = hindernisse[id]
	}
	if err != nil {
		return fmt.Errorf("UpdateTaskStatus failed: %w", err)
	}
	return nil
}

// UpdateTasksStatus ändert den Status mehrerer Anträge; bisher nennt zu jedem, wie er dabei aussah.
// Es liefert, welche sich geändert haben und welche inzwischen anders dastehen und so bleiben.
func (s *Store) UpdateTasksStatus(ctx context.Context, bisher map[int]domain.TaskStatus, status domain.TaskStatus, reason, wer string) (geaendert, anders []int, err error) {
	hindernisse, err := s.statusSetzen(ctx, bisher, status, reason, wer)
	if err != nil {
		return nil, nil, fmt.Errorf("UpdateTasksStatus failed: %w", err)
	}
	geaendert, anders = []int{}, []int{}
	for _, id := range slices.Sorted(maps.Keys(hindernisse)) {
		switch grund := hindernisse[id]; {
		case grund == nil:
			geaendert = append(geaendert, id)
		case !errors.Is(grund, domain.ErrUnveraendert):
			anders = append(anders, id)
		}
	}
	return geaendert, anders, nil
}

// ereignisZum: was im Verlauf steht, wenn ein Antrag in diesen Stand wechselt.
var ereignisZum = map[domain.TaskStatus]domain.EreignisArt{
	domain.StatusApproved:  domain.EreignisGenehmigt,
	domain.StatusRejected:  domain.EreignisAbgelehnt,
	domain.StatusOpen:      domain.EreignisWiederGeoeffnet,
	domain.StatusWithdrawn: domain.EreignisZurueckgezogen,
}

// hindernis sagt, warum ein Antrag nicht in den Stand ziel wechselt, nil, wenn er es tut. gesehen:
// wie er für den aussah, der ihn ändert. Wieder geöffnet wird nur Entschiedenes, zurückgezogen nur,
// worüber noch nicht entschieden ist.
func hindernis(jetzt, gesehen, ziel domain.TaskStatus) error {
	entschieden := slices.Contains(domain.Entschieden, jetzt)
	switch {
	case jetzt == "":
		return sql.ErrNoRows
	case jetzt == domain.StatusWithdrawn:
		return domain.ErrWithdrawn
	case jetzt == ziel, ziel == domain.StatusOpen && !entschieden:
		return domain.ErrUnveraendert
	case ziel == domain.StatusWithdrawn && entschieden:
		return domain.ErrNotEditable
	case !jetzt.GleichEntschieden(gesehen):
		return domain.ErrInzwischenAnders
	}
	return nil
}

// statusSetzen ist die eine Stelle für Statuswechsel: Sie ändert nur, was sich wirklich ändert,
// schreibt dafür das Ereignis in den Verlauf und liefert zu jedem Antrag das hindernis. Wiederöffnen
// lässt die Beteiligungen stehen und holt den Antrag aus dem Archiv; welcher Stand danach gilt, folgt
// aus ihnen. Zurückgezogenes liegt gleich im Archiv; die Links der Stellen gelten weiter und zeigen
// es ihnen.
func (s *Store) statusSetzen(ctx context.Context, bisher map[int]domain.TaskStatus, status domain.TaskStatus, reason, wer string) (map[int]error, error) {
	e := domain.Ereignis{Art: ereignisZum[status], Text: strings.TrimSpace(reason), Wer: wer}
	if e.Art == "" {
		return nil, fmt.Errorf("unbekannter Statuswechsel nach %q", status)
	}
	if status == domain.StatusOpen {
		e.Text = ""
	}
	decision, rejectionReason := buildStatusUpdateFields(status, reason)
	hindernisse := map[int]error{}
	err := s.inTransaktion(ctx, func(tx *sql.Tx) error {
		jetzt, err := antraegeSperren(ctx, tx, slices.Sorted(maps.Keys(bisher)))
		if err != nil {
			return err
		}
		geaendert := []int{}
		for _, id := range slices.Sorted(maps.Keys(bisher)) {
			hindernisse[id] = hindernis(jetzt[id], bisher[id], status)
			if hindernisse[id] == nil {
				geaendert = append(geaendert, id)
			}
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE tasks SET status = $1, decision_at = $2, rejection_reason = $3,
				archived_at = CASE WHEN $5 THEN NOW() WHEN $6 THEN NULL ELSE archived_at END
			WHERE id = ANY($4)`, status, decision, rejectionReason, pq.Array(geaendert),
			status == domain.StatusWithdrawn, status == domain.StatusOpen); err != nil {
			return err
		}
		if err := protokollieren(ctx, tx, e, geaendert...); err != nil || status != domain.StatusOpen {
			return err
		}
		return standAusBeteiligungen(ctx, tx, geaendert...)
	})
	return hindernisse, err
}

// antraegeSperren sperrt Anträge bis zum Ende der Transaktion und liefert ihren Stand. Wer mehrere
// sperrt, tut es nach der Nummer, und erst den Antrag, dann seine Stellen (vorDerEntscheidung,
// anfragenNachziehen, adresseUmziehen): Sonst warten zwei aufeinander, und Postgres bricht einen ab.
func antraegeSperren(ctx context.Context, tx *sql.Tx, ids []int) (map[int]domain.TaskStatus, error) {
	rows, err := tx.QueryContext(ctx, "SELECT id, status FROM tasks WHERE id = ANY($1) ORDER BY id FOR UPDATE", pq.Array(ids))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	stand := map[int]domain.TaskStatus{}
	for rows.Next() {
		var id int
		var status domain.TaskStatus
		if err := rows.Scan(&id, &status); err != nil {
			return nil, err
		}
		stand[id] = status
	}
	return stand, rows.Err()
}
