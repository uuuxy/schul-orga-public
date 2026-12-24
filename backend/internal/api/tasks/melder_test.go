package tasks

// Meldungen folgen dem Protokoll: Der Melder macht aus jedem offenen Ereignis die Mails an die,
// die es angeht, und schließt es dann. Links entstehen mit ihrer Mail.

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"schul-orga/backend/internal/api/live"
	"schul-orga/backend/internal/config"
	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/mail"
	"schul-orga/backend/internal/store"
)

// melderMit: Antrag 7 von mueller, der Hausmeister muss zustimmen, die Technik bekommt ihn zur
// Kenntnis. Die Mails landen in post, als „Empfänger | Betreff | Satz | Zitat | Link“.
func melderMit(offen []domain.Protokolleintrag) (*Handler, *store.MockStore, *[]string) {
	m := &store.MockStore{}
	n := &mail.MockNotifier{}
	var post []string
	m.OffeneMeldungenFunc = func(context.Context, int) ([]domain.Protokolleintrag, error) {
		rest := offen
		offen = nil
		return rest, nil
	}
	m.GetTasksByIDsFunc = func(_ context.Context, ids []int) ([]domain.Task, error) {
		return []domain.Task{{ID: 7, Title: "Wandertag", Category: "Tagesexkursion", Class: "7c",
			RequestorEmail: "mueller@schule.test", TeacherCode: "MUE", InternalNotes: "nur intern", Approvals: []domain.TaskApproval{
				{ID: 3, Role: "Hausmeister", Email: "hm@schule.test", Status: domain.StatusPendingApproval},
				{ID: 4, Role: "Technik", Email: "it@schule.test", Status: domain.StatusNotified},
			}}}, nil
	}
	n.SendenFunc = func(an string, n mail.Nachricht) error {
		post = append(post, strings.Join([]string{an, n.Betreff, n.Satz, n.Zitat, n.Link}, " | "))
		return nil
	}
	cfg := &config.Config{Server: config.ServerConfig{AppURL: "https://orga.test/"}}
	return NewHandler(m, n, cfg, &liveAufzeichnung{Hub: live.NeuerHub()}), m, &post
}

// liveAufzeichnung merkt sich, wem gezielt etwas live gemeldet wurde.
type liveAufzeichnung struct {
	*live.Hub
	an []string
}

func (l *liveAufzeichnung) AnAdressen(adressen []string, e live.Ereignis) {
	l.an = append(l.an, e.Art+": "+strings.Join(adressen, ", "))
}

func eintrag(nr int64, e domain.Ereignis) domain.Protokolleintrag {
	return domain.Protokolleintrag{Nr: nr, TaskID: 7, Ereignis: e}
}

func TestMelder_EinreichenUndAnfrage(t *testing.T) {
	h, m, post := melderMit([]domain.Protokolleintrag{
		eintrag(1, domain.Ereignis{Art: domain.EreignisEingereicht, Wer: "mueller@schule.test"}),
		eintrag(2, domain.Ereignis{Art: domain.EreignisAngefragt, Stelle: "Hausmeister", Wer: "mueller@schule.test"}),
		eintrag(3, domain.Ereignis{Art: domain.EreignisInformiert, Stelle: "Technik", Wer: "mueller@schule.test"}),
	})
	links := map[string]string{}
	m.StatusLinkSetzenFunc = func(_ context.Context, taskID int, token string) error {
		links["status"] = fmt.Sprintf("%d/%s", taskID, token)
		return nil
	}
	m.AnfrageLinkSetzenFunc = func(_ context.Context, beteiligung int, token string) error {
		links["anfrage"] = fmt.Sprintf("%d/%s", beteiligung, token)
		return nil
	}
	var gemeldet []int64
	m.GemeldetFunc = func(_ context.Context, nr int64) error { gemeldet = append(gemeldet, nr); return nil }

	h.MeldungenVersenden(context.Background())

	if !slices.Equal(gemeldet, []int64{1, 2, 3}) || len(*post) != 3 {
		t.Fatalf("gemeldet %v, Post %q", gemeldet, *post)
	}
	status, anfrage := strings.Split(links["status"], "/"), strings.Split(links["anfrage"], "/")
	if want := "mueller@schule.test | Eingegangen: Wandertag | " + mailtexte[domain.EreignisEingereicht].lehrkraft + " |  | https://orga.test/status/" + status[1]; status[0] != "7" || (*post)[0] != want {
		t.Errorf("Bestätigung %q, Link %v", (*post)[0], links["status"])
	}
	if want := "hm@schule.test | Ihre Zustimmung ist gefragt: Wandertag | " + mailtexte[domain.EreignisAngefragt].stelle + " |  | https://orga.test/approval/" + anfrage[1]; anfrage[0] != "3" || (*post)[1] != want {
		t.Errorf("Anfrage %q, Link %v", (*post)[1], links["anfrage"])
	}
	if !strings.HasPrefix((*post)[2], "it@schule.test | Zur Kenntnis: Wandertag | Sie bekommen diesen Antrag zur Kenntnis.") {
		t.Errorf("zur Kenntnis: %q", (*post)[2])
	}
	if strings.Contains(strings.Join(*post, "\n"), "nur intern") {
		t.Errorf("interne Notizen in einer Mail: %q", *post)
	}
	// Live erfahren es alle Beteiligten, bei jedem Ereignis.
	an := h.live.(*liveAufzeichnung).an
	if len(an) != 3 || an[0] != "antrag_geaendert: mueller@schule.test, hm@schule.test, it@schule.test" {
		t.Errorf("live: %q", an)
	}
}

// Stellen erfahren vom Zurückziehen, Ändern und Entscheiden; wer zustimmen muss, liest, was das
// für seine Antwort heißt.
func TestMelder_StellenErfahrenAlles(t *testing.T) {
	h, _, post := melderMit([]domain.Protokolleintrag{
		eintrag(4, domain.Ereignis{Art: domain.EreignisGeaendert, Text: "Titel, 1 neuer Anhang", Wer: "sl@schule.test"}),
		eintrag(5, domain.Ereignis{Art: domain.EreignisGenehmigt, Text: "Viel Spaß", Wer: "sl@schule.test"}),
		eintrag(6, domain.Ereignis{Art: domain.EreignisZurueckgezogen, Wer: "mueller@schule.test"}),
	})
	h.MeldungenVersenden(context.Background())
	want := []string{
		"mueller@schule.test | Geändert: Wandertag | Die Schulleitung hat Ihren Antrag geändert: Titel, 1 neuer Anhang. |  | https://orga.test/meine-antraege?antrag=7",
		"hm@schule.test | Geändert: Wandertag | Die Schulleitung hat den Antrag geändert: Titel, 1 neuer Anhang. Ihre Antwort steht noch aus. |  | https://orga.test/meine-freigaben?antrag=7",
		"it@schule.test | Geändert: Wandertag | Die Schulleitung hat den Antrag geändert: Titel, 1 neuer Anhang. |  | https://orga.test/meine-freigaben?antrag=7",
		"mueller@schule.test | Genehmigt: Wandertag | Die Schulleitung hat Ihren Antrag genehmigt. | Viel Spaß | https://orga.test/meine-antraege?antrag=7",
		"hm@schule.test | Genehmigt: Wandertag | Die Schulleitung hat den Antrag genehmigt. | Viel Spaß | https://orga.test/meine-freigaben?antrag=7",
		"it@schule.test | Genehmigt: Wandertag | Die Schulleitung hat den Antrag genehmigt. | Viel Spaß | https://orga.test/meine-freigaben?antrag=7",
		"hm@schule.test | Zurückgezogen: Wandertag | Die Lehrkraft hat den Antrag zurückgezogen. Ihre Antwort ist nicht mehr nötig. |  | https://orga.test/meine-freigaben?antrag=7",
		"it@schule.test | Zurückgezogen: Wandertag | Die Lehrkraft hat den Antrag zurückgezogen. |  | https://orga.test/meine-freigaben?antrag=7",
	}
	if !slices.Equal(*post, want) {
		t.Errorf("Post:\n%s\nerwartet:\n%s", strings.Join(*post, "\n"), strings.Join(want, "\n"))
	}
}

// Ändert die Lehrkraft, erfahren es die Stellen, sie selbst nicht. Wer schon geantwortet hat,
// liest, dass er seine Antwort ändern kann.
func TestMelder_LehrkraftAendert(t *testing.T) {
	h, m, post := melderMit([]domain.Protokolleintrag{
		eintrag(4, domain.Ereignis{Art: domain.EreignisGeaendert, Text: "Termin, Angaben", Wer: "Mueller@schule.test"}),
	})
	laden := m.GetTasksByIDsFunc
	m.GetTasksByIDsFunc = func(ctx context.Context, ids []int) ([]domain.Task, error) {
		antraege, err := laden(ctx, ids)
		antraege[0].Approvals[0].Status = domain.StatusApproved
		return antraege, err
	}
	h.MeldungenVersenden(context.Background())
	want := []string{
		"hm@schule.test | Geändert: Wandertag | Die Lehrkraft hat den Antrag geändert: Termin, Angaben. Passt Ihre Antwort noch? Ändern können Sie sie bis zur Entscheidung. |  | https://orga.test/meine-freigaben?antrag=7",
		"it@schule.test | Geändert: Wandertag | Die Lehrkraft hat den Antrag geändert: Termin, Angaben. |  | https://orga.test/meine-freigaben?antrag=7",
	}
	if !slices.Equal(*post, want) {
		t.Errorf("Post:\n%s\nerwartet:\n%s", strings.Join(*post, "\n"), strings.Join(want, "\n"))
	}
}

// Scheitert eine Mail, bleibt ihre Meldung offen und kommt im nächsten Lauf wieder dran; die
// übrigen gehen trotzdem hinaus.
func TestMelder_FehlschlagBleibtOffen(t *testing.T) {
	h, m, _ := melderMit([]domain.Protokolleintrag{
		eintrag(8, domain.Ereignis{Art: domain.EreignisKommentar, Text: "Bitte Liste", Wer: "sl@schule.test"}),
		eintrag(9, domain.Ereignis{Art: domain.EreignisZugestimmt, Stelle: "Hausmeister"}),
	})
	var gemeldet []int64
	m.GemeldetFunc = func(_ context.Context, nr int64) error { gemeldet = append(gemeldet, nr); return nil }
	n := h.notifier.(*mail.MockNotifier)
	n.SendenFunc = func(string, mail.Nachricht) error { return errors.New("Warteschlange voll") }
	h.MeldungenVersenden(context.Background())
	if !slices.Equal(gemeldet, []int64{9}) {
		t.Errorf("gemeldet %v, erwartet nur 9 (Zustimmung ohne Mail)", gemeldet)
	}
}

// Der Melder läuft nach einem Anstoß, ohne auf den Takt zu warten.
func TestMelder_Anstoss(t *testing.T) {
	h, m, _ := melderMit([]domain.Protokolleintrag{eintrag(10, domain.Ereignis{Art: domain.EreignisZugestimmt})})
	gemeldet := make(chan int64, 2)
	m.GemeldetFunc = func(_ context.Context, nr int64) error { gemeldet <- nr; return nil }
	ctx, ende := context.WithCancel(context.Background())
	defer ende()
	h.MelderStarten(ctx)
	if nr := <-gemeldet; nr != 10 {
		t.Fatalf("gemeldet %d", nr)
	}
	m.OffeneMeldungenFunc = func(context.Context, int) ([]domain.Protokolleintrag, error) {
		m.OffeneMeldungenFunc = nil
		return []domain.Protokolleintrag{eintrag(11, domain.Ereignis{Art: domain.EreignisZugestimmt})}, nil
	}
	h.Geaendert()
	if nr := <-gemeldet; nr != 11 {
		t.Errorf("nach dem Anstoß gemeldet %d, erwartet 11", nr)
	}
}

// Person und Vertretung bekommen in der Anfrage denselben Link: Ein zweiter würde den ersten
// ungültig machen.
func TestMelder_AnfrageAuchAnDieVertretung(t *testing.T) {
	h, m, post := melderMit([]domain.Protokolleintrag{
		eintrag(12, domain.Ereignis{Art: domain.EreignisAngefragt, Stelle: "Hausmeister", Wer: "sl@schule.test"}),
	})
	alt := m.GetTasksByIDsFunc
	m.GetTasksByIDsFunc = func(ctx context.Context, ids []int) ([]domain.Task, error) {
		antraege, err := alt(ctx, ids)
		antraege[0].Approvals[0].Vertretung = "hm2@schule.test"
		return antraege, err
	}
	gesetzt := 0
	m.AnfrageLinkSetzenFunc = func(context.Context, int, string) error { gesetzt++; return nil }
	h.MeldungenVersenden(context.Background())
	if len(*post) != 2 || gesetzt != 1 {
		t.Fatalf("Post %q, %d Links gesetzt", *post, gesetzt)
	}
	link := func(zeile string) string { return zeile[strings.LastIndex(zeile, " "):] }
	if !strings.HasPrefix((*post)[1], "hm2@schule.test | Ihre Zustimmung") || link((*post)[0]) != link((*post)[1]) {
		t.Errorf("Anfragen: %q", *post)
	}
}
