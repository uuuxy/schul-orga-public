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
// es erst eine Änderung ankreuzt. Nimmt eine das Kreuz weg, fällt sie weg.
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

	// Erst eine Änderung kreuzt sie an oder nimmt das Kreuz weg.
	schonDabei := []domain.TaskApproval{{Role: "Presse / Öffentlichkeit"}}
	for _, f := range []struct {
		alt       domain.Task
		neu       string
		dazu, weg int
	}{
		{domain.Task{ID: 7, Details: nein}, ja, 1, 0},
		{domain.Task{ID: 7, Details: nein}, nein, 0, 0},
		{domain.Task{ID: 7, Details: ja}, ja, 0, 0}, // die Schulleitung hat sie herausgenommen
		{domain.Task{ID: 7, Details: nein, Approvals: schonDabei}, ja, 0, 0},
		{domain.Task{ID: 7, Details: ja, Approvals: schonDabei}, nein, 0, 1},
	} {
		w, err := h.stellenwechsel(ctx, f.alt, domain.Task{ID: 7, Details: f.neu})
		if err != nil || len(w.Dazu) != f.dazu || len(w.Weg) != f.weg || (f.dazu == 1 && (w.Dazu[0].TaskID != 7 || w.Dazu[0].Email != "presse@schule.test")) {
			t.Errorf("%+v auf %s: %+v %v", f.alt, f.neu, w, err)
		}
	}
}
