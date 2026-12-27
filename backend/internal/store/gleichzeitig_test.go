// gleichzeitig_test.go – Mehrere ändern im selben Augenblick dasselbe. Zweierlei muss gelten: Niemand
// wartet auf jemanden, der auf ihn wartet (Postgres bräche nach einer Sekunde einen von beiden ab), und
// niemand überschreibt still, was ein anderer gerade getan hat.
package store

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"

	"schul-orga/backend/internal/domain"
)

// runden: so oft läuft jeder Fall. Standen sich zwei im Weg, traf es fast jede.
const runden = 10

// zugleich startet alle Schritte im selben Augenblick und liefert ihre Fehler.
func zugleich(schritte ...func() error) []error {
	fehler, los := make([]error, len(schritte)), make(chan struct{})
	var wg sync.WaitGroup
	for i, schritt := range schritte {
		wg.Go(func() { <-los; fehler[i] = schritt() })
	}
	close(los)
	wg.Wait()
	return fehler
}

// antwortVon: Die Stelle stimmt dem Antrag zu.
func antwortVon(t *testing.T, s *Store, antrag int, rolle string) func() error {
	t.Helper()
	var id int
	pruefe(t, s.db.QueryRow("SELECT id FROM task_approvals WHERE task_id = $1 AND role = $2", antrag, rolle).Scan(&id))
	return func() error {
		return s.AntwortZurBeteiligung(context.Background(), id, domain.StatusApproved, "", "")
	}
}

// Die Lehrkraft ändert die Klasse, während die bisherige Zweigleitung antwortet: Entweder zählt die
// Antwort noch, oder die Stelle ist nicht mehr gefragt. Der Antrag wartet danach auf die neue.
func TestGleichzeitig_AntwortUndAenderung(t *testing.T) {
	s, ctx := NewTestStore(t), context.Background()
	for range runden {
		id := antragMitStellen(t, s, stelle("Gymnasium", domain.StatusPendingApproval))
		neu := stelle("Realschule", domain.StatusPendingApproval)
		neu.TaskID, neu.Token = id, ""
		fehler := zugleich(antwortVon(t, s, id, "Gymnasium"), func() error {
			return s.UpdateTask(ctx, domain.Task{ID: id, Title: "Ausflug", Class: "7R1"}, nil,
				domain.Stellenwechsel{Weg: []string{"Gymnasium"}, Dazu: []domain.TaskApproval{neu}}, domain.Ereignis{Text: "Klasse"})
		})
		if fehler[0] != nil && !errors.Is(fehler[0], sql.ErrNoRows) {
			t.Errorf("Antwort: %v", fehler[0])
		}
		pruefe(t, fehler[1])
		erwarteStand(t, s, id, domain.StatusPendingApproval, "nach der Änderung")
	}
}

// Eine Lehrkraft, die auch eine Stelle ist, bekommt eine neue Adresse und die Stelle eine neue Person,
// während die Stelle antwortet und an den Anträgen etwas geändert wird.
func TestGleichzeitig_NeueAdresseUndNeuePerson(t *testing.T) {
	s, ctx := NewTestStore(t), context.Background()
	lk := eintragen(t, s, "lehrkraft@schule.test", "LK")
	for i, neue := range []string{"eins@schule.test", "zwei@schule.test", "drei@schule.test"} {
		technik := domain.Department{ID: "role_technik", Name: "Technik", ManagerEmail: "lehrkraft@schule.test"}
		pruefe(t, s.SaveLehrkraft(ctx, domain.Lehrkraft{ID: lk.ID, Kuerzel: "LK", Email: technik.ManagerEmail}))
		pruefe(t, s.UpdateDepartment(ctx, technik, "sl@schule.test"))
		technik.ManagerEmail = neue
		schritte := []func() error{
			func() error { return s.UpdateDepartment(ctx, technik, "sl@schule.test") },
			func() error {
				return s.SaveLehrkraft(ctx, domain.Lehrkraft{ID: lk.ID, Kuerzel: "LK", Email: "neu-" + neue})
			},
		}
		for n := range 20 {
			b := stelle("Technik", domain.StatusPendingApproval)
			b.Email = "lehrkraft@schule.test"
			id := antragMitStellen(t, s, b)
			schritte = append(schritte, antwortVon(t, s, id, "Technik"))
			if n%2 == 0 {
				anhang := hochladen(t, s, "plan.pdf", "lehrkraft@schule.test")
				schritte = append(schritte, func() error {
					return s.UpdateTask(ctx, domain.Task{ID: id, Title: "Ausflug"}, []int{anhang},
						domain.Stellenwechsel{Weg: []string{"Technik"}}, domain.Ereignis{Text: "Titel", Wer: "lehrkraft@schule.test"})
				})
			}
		}
		for _, err := range zugleich(schritte...) {
			// Ist die Stelle nicht mehr gefragt oder gehört der Anhang schon der neuen Adresse, ist das richtig so.
			if err != nil && !errors.Is(err, sql.ErrNoRows) && !errors.Is(err, domain.ErrAnhangFehlt) {
				t.Errorf("Runde %d: %v", i+1, err)
			}
		}
	}
}

// Zwei entscheiden im selben Augenblick über dieselben Anträge, der eine so, der andere anders. Über
// jeden Antrag entscheidet einer; der andere erfährt, welche inzwischen anders dastehen.
func TestGleichzeitig_ZweiEntscheidungen(t *testing.T) {
	s, ctx := NewTestStore(t), context.Background()
	for range runden {
		ids := []int{}
		for range 10 {
			ids = append(ids, antragMitStellen(t, s))
		}
		gesehen := wieGesehen(t, s, ids...)
		var ja, nein, jaAnders, neinAnders []int
		for _, err := range zugleich(
			func() (err error) {
				ja, jaAnders, err = s.UpdateTasksStatus(ctx, gesehen, domain.StatusApproved, "", "eins@schule.test")
				return err
			},
			func() (err error) {
				nein, neinAnders, err = s.UpdateTasksStatus(ctx, gesehen, domain.StatusRejected, "", "zwei@schule.test")
				return err
			}) {
			pruefe(t, err)
		}
		if !slices.Equal(ja, neinAnders) || !slices.Equal(nein, jaAnders) || len(ja)+len(nein) != len(ids) {
			t.Errorf("genehmigt %v (anders %v), abgelehnt %v (anders %v)", ja, jaAnders, nein, neinAnders)
		}
		for _, id := range ids {
			if got := verlaufAls(verlaufVon(t, s, id)); strings.Contains(got, "genehmigt") == strings.Contains(got, "abgelehnt") {
				t.Errorf("Antrag %d: %s", id, got)
			}
		}
	}
}

// Lehrkraft und Schulleitung speichern dasselbe Formular im selben Augenblick, und zwei schreiben in die
// Notizen: Einer kommt durch, der andere erfährt es.
func TestGleichzeitig_ZweiFormulareZweiNotizen(t *testing.T) {
	s, ctx := NewTestStore(t), context.Background()
	for range runden {
		id := antragMitStellen(t, s)
		formular := func(titel string) func() error {
			return func() error {
				return s.UpdateTask(ctx, domain.Task{ID: id, Title: titel}, nil, domain.Stellenwechsel{}, domain.Ereignis{Text: "Titel"})
			}
		}
		notiz := func(text string) func() error {
			return func() error { return s.UpdateTaskNotes(ctx, id, "", text) }
		}
		fehler := zugleich(formular("eins"), formular("zwei"), notiz("eins"), notiz("zwei"))
		antrag, err := s.GetTaskByID(ctx, id)
		pruefe(t, err)
		for was, paar := range map[string]struct {
			fehler []error
			steht  string
		}{"Formular": {fehler[:2], antrag.Title}, "Notizen": {fehler[2:], antrag.InternalNotes}} {
			gewinnt := map[bool]string{true: "eins", false: "zwei"}[paar.fehler[0] == nil]
			if (paar.fehler[0] == nil) == (paar.fehler[1] == nil) || paar.steht != gewinnt {
				t.Errorf("%s: %v, danach steht %q da", was, paar.fehler, paar.steht)
			}
			if err := errors.Join(paar.fehler...); !errors.Is(err, domain.ErrInzwischenAnders) {
				t.Errorf("%s: %v, erwartet ErrInzwischenAnders", was, err)
			}
		}
	}
}
