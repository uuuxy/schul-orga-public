package store

// Der Verlauf als Protokoll gegen die echte Datenbank: Jede Änderung schreibt ihr Ereignis,
// nichts wird gelöscht, und ein Eintrag lässt sich nicht ändern.

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"schul-orga/backend/internal/domain"
)

// verlaufAls schreibt einen Verlauf als „art stelle: text (wer) | …“.
func verlaufAls(verlauf []domain.Ereignis) string {
	teile := make([]string, 0, len(verlauf))
	for _, e := range verlauf {
		z := string(e.Art)
		if e.Stelle != "" {
			z += " " + e.Stelle
		}
		if e.Text != "" {
			z += ": " + e.Text
		}
		if e.Wer != "" {
			z += " (" + e.Wer + ")"
		}
		teile = append(teile, z)
	}
	return strings.Join(teile, " | ")
}

// verlaufVon liest nur das Protokoll, damit es auch die Migrations-Tests auf älterem Schema nutzen.
func verlaufVon(t *testing.T, s *Store, id int) []domain.Ereignis {
	t.Helper()
	verlauf, err := s.verlaufFuer(context.Background(), []int{id})
	if err != nil {
		t.Fatal(err)
	}
	return verlauf[id]
}

func pruefe(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// Vorher löschten Wiederöffnen und das Entfernen einer Stelle, was geschehen war, und der
// Verlauf wurde aus dem übrigen Stand zusammengesetzt.
func TestVerlauf_VonAnfangBisEnde(t *testing.T) {
	s := NewTestStore(t)
	ctx := context.Background()
	sl := "sl@schule.test"
	id := antragMitStellen(t, s, stelle("Zweigleitung", domain.StatusPendingApproval),
		stelle("Hausmeister", domain.StatusPendingApproval), stelle("Presse", domain.StatusNotified))
	technik := stelle("Technik", domain.StatusPendingApproval)
	technik.TaskID = id
	pruefe(t, s.CreateTaskApproval(ctx, technik, sl))
	pruefe(t, antwortZumLink(s, ctx, "link-Hausmeister", domain.StatusRejected, "Halle belegt"))
	pruefe(t, s.DeleteTaskApproval(ctx, id, "Technik", sl))
	pruefe(t, s.DeleteTaskApproval(ctx, id, "Technik", sl)) // schon weg: kein zweiter Eintrag
	pruefe(t, antwortZumLink(s, ctx, "link-Zweigleitung", domain.StatusApproved, ""))
	pruefe(t, s.UpdateTaskStatus(ctx, id, domain.StatusOpen, domain.StatusApproved, "", sl))
	pruefe(t, s.UpdateTaskStatus(ctx, id, domain.StatusApproved, domain.StatusRejected, "Halle belegt", sl))
	pruefe(t, s.UpdateTaskStatus(ctx, id, domain.StatusRejected, domain.StatusOpen, "", sl))

	erwartet := "eingereicht (lehrkraft@schule.test) | angefragt Zweigleitung | angefragt Hausmeister | informiert Presse" +
		" | angefragt Technik (sl@schule.test) | einwand Hausmeister: Halle belegt (hausmeister@schule.test)" +
		" | stelle_entfernt Technik (sl@schule.test) | zugestimmt Zweigleitung (zweigleitung@schule.test)" +
		" | genehmigt (sl@schule.test) | abgelehnt: Halle belegt (sl@schule.test) | wieder_geoeffnet (sl@schule.test)"
	verlauf := verlaufVon(t, s, id)
	if got := verlaufAls(verlauf); got != erwartet {
		t.Errorf("Verlauf:\n%s\nerwartet:\n%s", got, erwartet)
	}
	for _, e := range verlauf {
		if e.Zeit == nil || time.Since(*e.Zeit) > time.Minute {
			t.Errorf("%s ohne passende Zeit: %v", e.Art, e.Zeit)
		}
	}

	// Die Antworten bleiben nach dem Wiederöffnen stehen; niemand fehlt mehr.
	erwarteStand(t, s, id, domain.StatusOpen, "wieder geöffnet")
	approvals, err := s.GetTaskApprovals(ctx, id)
	if err != nil || len(approvals) != 3 {
		t.Errorf("Beteiligungen nach dem Wiederöffnen: %+v %v", approvals, err)
	}

	// „Meine Anträge“ zeigt denselben Verlauf.
	eigene, err := s.GetTasksByRequestor(ctx, "Lehrkraft@Schule.test", 10)
	if err != nil || len(eigene) != 1 || verlaufAls(eigene[0].Verlauf) != erwartet {
		t.Errorf("Meine Anträge: %v %v", eigene, err)
	}
}

// Ein doppelter Klick oder eine Sammelaktion über schon Entschiedenes ändert nichts und
// schreibt nichts.
func TestVerlauf_NurWasSichAendert(t *testing.T) {
	s := NewTestStore(t)
	ctx := context.Background()
	genehmigt := antragMitStellen(t, s)
	offen := antragMitStellen(t, s)
	pruefe(t, s.UpdateTaskStatus(ctx, genehmigt, domain.StatusOpen, domain.StatusApproved, "", ""))
	if err := s.UpdateTaskStatus(ctx, genehmigt, domain.StatusOpen, domain.StatusApproved, "", ""); !errors.Is(err, domain.ErrUnveraendert) {
		t.Errorf("zweites Genehmigen: %v, erwartet domain.ErrUnveraendert", err)
	}
	if err := s.UpdateTaskStatus(ctx, offen, domain.StatusOpen, domain.StatusOpen, "", ""); !errors.Is(err, domain.ErrUnveraendert) {
		t.Errorf("Unentschiedenes wieder öffnen: %v, erwartet domain.ErrUnveraendert", err)
	}

	geaendert, _, err := s.UpdateTasksStatus(ctx, wieGesehen(t, s, genehmigt, offen), domain.StatusApproved, "", "")
	if err != nil || len(geaendert) != 1 || geaendert[0] != offen {
		t.Errorf("gesammelt geändert: %v %v, erwartet nur %d", geaendert, err, offen)
	}
	for _, id := range []int{genehmigt, offen} {
		if got := verlaufAls(verlaufVon(t, s, id)); got != "eingereicht (lehrkraft@schule.test) | genehmigt" {
			t.Errorf("Antrag %d: %s", id, got)
		}
	}
}

func TestVerlauf_Zurueckgezogen(t *testing.T) {
	s := NewTestStore(t)
	id := antragMitStellen(t, s, stelle("Technik", domain.StatusPendingApproval))
	ctx := context.Background()
	pruefe(t, s.UpdateTaskStatus(ctx, id, domain.StatusOpen, domain.StatusWithdrawn, "", "Lehrkraft@schule.test"))
	if got := verlaufAls(verlaufVon(t, s, id)); got != "eingereicht (lehrkraft@schule.test) | angefragt Technik | zurueckgezogen (Lehrkraft@schule.test)" {
		t.Errorf("Verlauf: %s", got)
	}
	if a, err := s.GetTaskByID(ctx, id); err != nil || a.ArchivedAt == nil || a.DecisionAt == nil {
		t.Errorf("liegt nicht im Archiv: %+v %v", a, err)
	}
	for ziel, will := range map[domain.TaskStatus]error{domain.StatusApproved: domain.ErrWithdrawn, domain.StatusWithdrawn: domain.ErrWithdrawn} {
		if err := s.UpdateTaskStatus(ctx, id, domain.StatusOpen, ziel, "", ""); !errors.Is(err, will) {
			t.Errorf("danach %s: %v, erwartet %v", ziel, err, will)
		}
	}
	entschieden := antragMitStellen(t, s)
	pruefe(t, s.UpdateTaskStatus(ctx, entschieden, domain.StatusOpen, domain.StatusApproved, "", ""))
	if err := s.UpdateTaskStatus(ctx, entschieden, domain.StatusOpen, domain.StatusWithdrawn, "", ""); !errors.Is(err, domain.ErrNotEditable) {
		t.Errorf("Entschiedenes zurückgezogen: %v, erwartet domain.ErrNotEditable", err)
	}
}

// Ändern lässt sich ein Eintrag nicht, gelöscht wird er nur mit seinem Antrag.
func TestVerlauf_WirdNurErgaenzt(t *testing.T) {
	s := NewTestStore(t)
	id := antragMitStellen(t, s)
	if _, err := s.db.Exec("UPDATE task_ereignisse SET text = 'anders' WHERE task_id = $1", id); err == nil {
		t.Error("Eintrag im Verlauf ließ sich ändern")
	}
	if _, err := s.db.Exec("DELETE FROM tasks WHERE id = $1", id); err != nil {
		t.Fatalf("Antrag samt Verlauf löschen: %v", err)
	}
	var uebrig int
	pruefe(t, s.db.QueryRow("SELECT count(*) FROM task_ereignisse WHERE task_id = $1", id).Scan(&uebrig))
	if uebrig != 0 {
		t.Errorf("%d Einträge ohne Antrag", uebrig)
	}
}

// Ein Kommentar steht im Verlauf, mit der Adresse dessen, der ihn geschrieben hat, vor und nach
// der Entscheidung. Vorher kannte das Protokoll die Art „kommentar“ nicht (Migration 053).
func TestVerlauf_Kommentar(t *testing.T) {
	s := NewTestStore(t)
	ctx := context.Background()
	sl := "sl@schule.test"
	id := antragMitStellen(t, s)
	pruefe(t, s.KommentarSchreiben(ctx, id, "", "Bitte Raum 204 nehmen.", sl))
	pruefe(t, s.UpdateTaskStatus(ctx, id, domain.StatusOpen, domain.StatusApproved, "", sl))
	pruefe(t, s.KommentarSchreiben(ctx, id, "", "Schlüssel beim Hausmeister.", sl))

	erwartet := "eingereicht (lehrkraft@schule.test) | kommentar: Bitte Raum 204 nehmen. (sl@schule.test)" +
		" | genehmigt (sl@schule.test) | kommentar: Schlüssel beim Hausmeister. (sl@schule.test)"
	if got := verlaufAls(verlaufVon(t, s, id)); got != erwartet {
		t.Errorf("Verlauf:\n%s\nerwartet:\n%s", got, erwartet)
	}
	if err := s.KommentarSchreiben(ctx, id+1000, "", "Ins Leere", sl); err == nil {
		t.Error("Kommentar zu einem Antrag, den es nicht gibt")
	}
}
