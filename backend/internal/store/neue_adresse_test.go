package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"testing"
	"time"

	"schul-orga/backend/internal/domain"
)

// woSteht nennt jede Spalte, in der die Adresse noch vorkommt, in welcher Tabelle auch immer: Kommt eine
// neue dazu, die an einer Adresse hängt, fällt hier auf, dass der Umzug sie vergisst.
func woSteht(t *testing.T, s *Store, adresse string) []string {
	t.Helper()
	rows, err := s.db.Query(`SELECT table_name, column_name FROM information_schema.columns
		WHERE table_schema = 'public' AND data_type IN ('text', 'character varying') ORDER BY 1, 2`)
	pruefe(t, err)
	defer rows.Close()
	var spalten [][2]string
	for rows.Next() {
		var sp [2]string
		pruefe(t, rows.Scan(&sp[0], &sp[1]))
		spalten = append(spalten, sp)
	}
	pruefe(t, rows.Err())
	orte := []string{}
	for _, sp := range spalten {
		var da bool
		pruefe(t, s.db.QueryRow(fmt.Sprintf(`SELECT EXISTS (SELECT 1 FROM %q WHERE LOWER(%q) LIKE '%%' || $1 || '%%')`, sp[0], sp[1]), adresse).Scan(&da))
		if da {
			orte = append(orte, sp[0]+"."+sp[1])
		}
	}
	return orte
}

func TestNeueAdresse_AllesKommtMit(t *testing.T) {
	s, ctx := NewTestStore(t), context.Background()
	const alt, neu = "mueller@schule.test", "schmidt@schule.test"
	mueller := eintragen(t, s, alt, "MUE")
	pruefe(t, s.SetzeMeineFaecher(ctx, mueller.ID, []string{"M"}))
	pruefe(t, s.UpdateUserRole(ctx, alt, domain.RoleAdmin))
	pruefe(t, s.SaveSession(ctx, "sitzung", "csrf", alt, time.Now().Add(time.Hour)))
	pruefe(t, s.UpdateDepartment(ctx, domain.Department{ID: "role_technik", Name: "Technik", ManagerEmail: alt, Vertretung: alt}, "sl@schule.test"))
	technik := stelle("Technik", domain.StatusPendingApproval)
	technik.Email, technik.Vertretung = "Mueller@schule.test", alt
	id, err := s.CreateTaskWithAttachments(ctx, domain.Task{Title: "Ausflug", Category: "Test", TeacherCode: "MUE",
		RequestorEmail: "Mueller@Schule.test", Status: domain.StatusOpen}, nil, []domain.TaskApproval{technik})
	pruefe(t, err)
	hochladen(t, s, "plan.pdf", alt)
	pruefe(t, s.KommentarSchreiben(ctx, id, "", "Mit Fahrrad.", alt))
	if orte := woSteht(t, s, alt); len(orte) < 9 {
		t.Fatalf("Der Test deckt zu wenig ab: %v", orte)
	}

	pruefe(t, s.SaveLehrkraft(ctx, domain.Lehrkraft{ID: mueller.ID, Email: neu, Kuerzel: "SMI", Nachname: "Schmidt"}))
	if orte := woSteht(t, s, alt); len(orte) != 0 {
		t.Errorf("Die alte Adresse steht noch in %v", orte)
	}
	l, err := s.GetLehrkraft(ctx, neu)
	if err != nil || l.ID != mueller.ID || l.Kuerzel != "SMI" {
		t.Errorf("Lehrkraft: %+v %v", l, err)
	}
	if faecher, err := s.GetMeineFaecher(ctx, l.ID); err != nil || len(faecher) != 1 {
		t.Errorf("Fächer: %+v %v", faecher, err)
	}
	antrag, err := s.GetTaskByID(ctx, id)
	pruefe(t, err)
	if antrag.RequestorEmail != neu || antrag.TeacherCode != "SMI" {
		t.Errorf("Antrag von %s (%s)", antrag.RequestorEmail, antrag.TeacherCode)
	}
	if letztes := antrag.Verlauf[len(antrag.Verlauf)-1]; letztes.Von != domain.VonLehrkraft {
		t.Errorf("Der alte Kommentar kommt von %q", letztes.Von)
	}
}

func TestNeueAdresse_NurEineFreie(t *testing.T) {
	s, ctx := NewTestStore(t), context.Background()
	mueller, weber := eintragen(t, s, "mueller@schule.test", "MUE"), eintragen(t, s, "weber@schule.test", "WEB")
	aendern := func(id int, email string) error {
		return s.SaveLehrkraft(ctx, domain.Lehrkraft{ID: id, Email: email, Kuerzel: "MUE"})
	}
	if err := aendern(mueller.ID, "weber@schule.test"); !errors.Is(err, domain.ErrAdresseVergeben) {
		t.Errorf("vergebene Adresse: %v", err)
	}
	if got := kollegium(t, s); got != "MUE=mueller@schule.test WEB=weber@schule.test" {
		t.Errorf("Kollegium: %s", got)
	}
	// Wer entfernt ist, gibt die Adresse frei.
	pruefe(t, s.DeleteLehrkraft(ctx, weber.ID))
	pruefe(t, aendern(mueller.ID, "weber@schule.test"))
	if err := aendern(weber.ID, "neu@schule.test"); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("entfernte Lehrkraft: %v", err)
	}
}

// Am Verlauf lässt sich sonst nichts ändern.
func TestNeueAdresse_VerlaufBleibt(t *testing.T) {
	s := NewTestStore(t)
	antragMitStellen(t, s)
	for _, spalte := range []string{"art = 'genehmigt'", "text = 'x'", "stelle = 'x'", "zeit = NOW()"} {
		if _, err := s.db.Exec("UPDATE task_ereignisse SET " + spalte); err == nil {
			t.Errorf("%s ging durch", spalte)
		}
	}
}
