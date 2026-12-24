package tasks

import (
	"context"
	"slices"
	"strings"
	"testing"

	"schul-orga/backend/internal/domain"
)

// Beim Einreichen gelten die Regeln der Kategorie: Gefragt werden die Leitungen aller Zweige der
// Klassen, wer zwei Zweige leitet, einmal. Wer zur Kenntnis bekommt, muss nicht zustimmen, eine
// Stelle ohne Adresse fällt weg.
func TestBeteiligteAmAnfang_NachDenRegeln(t *testing.T) {
	h, m := setupTestHandler()
	m.StellenFuerKategorieFunc = func(_ context.Context, kategorie string) ([]domain.Department, error) {
		if kategorie != "Konzert" {
			return nil, nil
		}
		return []domain.Department{
			{ID: domain.StelleZweigleitung, Name: "Zweigleitung", ManagerEmail: "zl@schule.test"},
			{ID: "role_hausmeister", Name: "Hausmeister", ManagerEmail: "hm@schule.test"},
			{ID: "role_presse", Name: "Presse / Öffentlichkeit", ManagerEmail: "presse@schule.test", ZurKenntnis: true},
			{ID: "role_technik", Name: "Technik"},
		}, nil
	}
	m.GetDepartmentByIDFunc = func(_ context.Context, id string) (*domain.Department, error) {
		adresse := map[string]string{"gymnasium": "gym@schule.test", "realschule": "hr@schule.test", "hauptschule": "hr@schule.test"}[id]
		return &domain.Department{ID: id, Name: strings.ToUpper(id[:1]) + id[1:], Art: domain.ArtZweig, ManagerEmail: adresse}, nil
	}

	for klassen, zweigleitungen := range map[string][]string{
		"8G1":           {"Zweigleitung Gymnasium gym@schule.test"},
		"8G1, 8R1, 9H2": {"Zweigleitung Gymnasium gym@schule.test", "Zweigleitung Realschule hr@schule.test"}, // leitet auch die Hauptschule
		"5a":            {"Zweigleitung zl@schule.test"},                                                      // die Unterstufe hat keine Adresse
	} {
		got, err := h.beteiligteAmAnfang(context.Background(), domain.Task{Category: "Konzert", Class: klassen})
		if err != nil {
			t.Fatal(err)
		}
		var namen []string
		for _, b := range got {
			namen = append(namen, b.Role+" "+b.Email+map[domain.TaskStatus]string{domain.StatusNotified: " zur Kenntnis"}[b.Status])
		}
		want := append(zweigleitungen, "Hausmeister hm@schule.test", "Presse / Öffentlichkeit presse@schule.test zur Kenntnis")
		if !slices.Equal(namen, want) {
			t.Errorf("%s: %q, erwartet %q", klassen, namen, want)
		}
	}
	if keine, _ := h.beteiligteAmAnfang(context.Background(), domain.Task{Category: "Sonstiges"}); len(keine) != 0 {
		t.Errorf("Kategorie ohne Regel: %+v", keine)
	}
}

// „Presse informieren“ am Formular der Veranstaltung: Die Stelle bekommt den Antrag, einmal, auch wenn
// ihn erst eine Änderung ankreuzt.
func TestPresseInformieren(t *testing.T) {
	const ja, nein = `{"press_needed":true}`, `{"press_needed":false}`
	h, m := setupTestHandler()
	ctx := context.Background()
	presse := domain.Department{ID: domain.StellePresse, Name: "Presse / Öffentlichkeit", ManagerEmail: "presse@schule.test", ZurKenntnis: true}
	m.GetDepartmentByIDFunc = func(_ context.Context, id string) (*domain.Department, error) {
		if id != domain.StellePresse {
			return nil, nil
		}
		return &presse, nil
	}
	m.StellenFuerKategorieFunc = func(_ context.Context, kategorie string) ([]domain.Department, error) {
		if kategorie == "Konzert" {
			return []domain.Department{presse}, nil
		}
		return nil, nil
	}
	for _, f := range []struct {
		kategorie, details string
		stellen            int
	}{{"Veranstaltung", ja, 1}, {"Veranstaltung", nein, 0}, {"Veranstaltung", "", 0}, {"Konzert", ja, 1}} {
		got, err := h.beteiligteAmAnfang(ctx, domain.Task{Category: f.kategorie, Details: f.details})
		if err != nil || len(got) != f.stellen || (f.stellen > 0 && got[0].Status != domain.StatusNotified) {
			t.Errorf("%+v: %+v %v", f, got, err)
		}
	}

	nachgeholt := 0
	m.CreateTaskApprovalFunc = func(_ context.Context, b domain.TaskApproval, wer string) error {
		if b.TaskID != 7 || b.Email != "presse@schule.test" || wer != "lk@schule.test" {
			t.Errorf("nachgeholt: %+v von %s", b, wer)
		}
		nachgeholt++
		return nil
	}
	schonDabei := []domain.TaskApproval{{Role: "Presse / Öffentlichkeit"}}
	for _, f := range []struct {
		alt      domain.Task
		neu      string
		erwartet int
	}{
		{domain.Task{ID: 7, Details: nein}, ja, 1},
		{domain.Task{ID: 7, Details: nein}, nein, 0},
		{domain.Task{ID: 7, Details: ja}, ja, 0}, // die Schulleitung hat sie herausgenommen
		{domain.Task{ID: 7, Details: nein, Approvals: schonDabei}, ja, 0},
	} {
		nachgeholt = 0
		h.presseNachholen(ctx, f.alt, domain.Task{ID: 7, Details: f.neu}, "lk@schule.test")
		if nachgeholt != f.erwartet {
			t.Errorf("%+v auf %s: %d-mal nachgeholt", f.alt, f.neu, nachgeholt)
		}
	}
}
