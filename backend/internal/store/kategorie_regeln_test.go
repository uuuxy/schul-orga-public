package store

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"testing"

	"schul-orga/backend/internal/domain"
)

func stellenVon(t *testing.T, s *Store, kategorie string) []string {
	t.Helper()
	kategorien, err := s.GetCategories(context.Background())
	pruefe(t, err)
	for _, k := range kategorien {
		if k.Name == kategorie {
			return k.Stellen
		}
	}
	t.Fatalf("Kategorie %q fehlt", kategorie)
	return nil
}

// Regeln je Kategorie (Migration 055): Was vorher fest im Code stand, steht als Regel da; eine
// Kategorie nimmt nur Stellen, keine Zweige und nichts Unbekanntes.
func TestRegelnJeKategorie(t *testing.T) {
	s := NewTestStore(t)
	ctx := context.Background()

	stellen, err := s.StellenFuerKategorie(ctx, "Tagesexkursion")
	pruefe(t, err)
	if len(stellen) != 1 || stellen[0].ID != domain.StelleZweigleitung || stellen[0].ZurKenntnis {
		t.Fatalf("Tagesexkursion: %+v, erwartet die Zweigleitung, die zustimmen muss", stellen)
	}

	pruefe(t, s.CreateCategory(ctx, domain.Category{Name: "Konzert", Color: "#4285F4",
		Stellen: []string{"role_presse", "role_hausmeister", "unterstufe", "gibt_es_nicht"}}))
	if got := stellenVon(t, s, "Konzert"); !slices.Equal(got, []string{"role_hausmeister", "role_presse"}) {
		t.Errorf("Stellen: %v", got)
	}
	stellen, err = s.StellenFuerKategorie(ctx, "Konzert")
	pruefe(t, err)
	if len(stellen) != 2 || stellen[0].Name != "Hausmeister" || stellen[1].Name != "Presse / Öffentlichkeit" || !stellen[1].ZurKenntnis {
		t.Errorf("Stellen der Kategorie: %+v", stellen)
	}

	var id int
	pruefe(t, s.db.QueryRow("SELECT id FROM categories WHERE name = 'Konzert'").Scan(&id))
	pruefe(t, s.UpdateCategory(ctx, domain.Category{ID: id, Name: "Konzert", Color: "#000000"}))
	if got := stellenVon(t, s, "Konzert"); len(got) != 2 {
		t.Errorf("ohne Angabe geändert: %v", got)
	}
	pruefe(t, s.UpdateCategory(ctx, domain.Category{ID: id, Name: "Konzert", Color: "#000000", Stellen: []string{}}))
	if got := stellenVon(t, s, "Konzert"); len(got) != 0 {
		t.Errorf("leer gesetzt, aber noch %v", got)
	}
	if got := stellenVon(t, s, "Sonstiges"); got == nil || len(got) != 0 {
		t.Errorf("Kategorie ohne Regel: %#v, erwartet eine leere Liste", got)
	}
}

// Die Abteilungen kennen ihre Art: Zweige sagen, wer für welche Klassen zuständig ist.
func TestAbteilungenMitArt(t *testing.T) {
	s := NewTestStore(t)
	d, err := s.GetDepartmentByID(context.Background(), "gymnasium")
	pruefe(t, err)
	if d == nil || d.Art != "zweig" {
		t.Errorf("Gymnasium: %+v", d)
	}
	if d, _ := s.GetDepartmentByID(context.Background(), "gibt_es_nicht"); d != nil {
		t.Errorf("unbekannte Abteilung: %+v", d)
	}
}

// Ein neuer Name gilt auch für die gestellten Anträge. Antragsarten mit eigenem Formular behalten
// ihren Namen und lassen sich nicht löschen.
func TestKategorieUmbenennenUndLoeschen(t *testing.T) {
	s, ctx := NewTestStore(t), context.Background()
	nummer := func(name string) (id int) {
		pruefe(t, s.db.QueryRow(`SELECT id FROM categories WHERE name = $1`, name).Scan(&id))
		return id
	}
	pruefe(t, s.CreateCategory(ctx, domain.Category{Name: "Konzert", Color: "#4285F4"}))
	antrag, err := s.CreateTaskWithAttachments(ctx, domain.Task{
		Title: "Herbstkonzert", TeacherCode: "MUE", RequestorEmail: "mueller@schule.test", Category: "Konzert", Class: "5g1", Status: domain.StatusOpen}, nil, nil)
	pruefe(t, err)
	konzert, ausflug := nummer("Konzert"), nummer("Tagesexkursion")

	pruefe(t, s.UpdateCategory(ctx, domain.Category{ID: konzert, Name: "Musikabend", Color: "#4285F4"}))
	gelesen, err := s.GetTaskByID(ctx, antrag)
	pruefe(t, err)
	if gelesen.Category != "Musikabend" {
		t.Errorf("Der Antrag heißt noch %q", gelesen.Category)
	}
	pruefe(t, s.UpdateCategory(ctx, domain.Category{ID: ausflug, Name: "Tagesexkursion", Color: "#112233"}))
	for name, err := range map[string]error{
		"umbenannt": s.UpdateCategory(ctx, domain.Category{ID: ausflug, Name: "Ausflug", Color: "#112233"}),
		"gelöscht":  s.DeleteCategory(ctx, ausflug),
	} {
		if !errors.Is(err, domain.ErrFesteKategorie) {
			t.Errorf("Tagesexkursion %s: %v", name, err)
		}
	}
	pruefe(t, s.DeleteCategory(ctx, konzert))
	for name, err := range map[string]error{
		"geändert": s.UpdateCategory(ctx, domain.Category{ID: konzert, Name: "Weg", Color: "#112233"}),
		"gelöscht": s.DeleteCategory(ctx, konzert),
	} {
		if !errors.Is(err, sql.ErrNoRows) {
			t.Errorf("Unbekannte Kategorie %s: %v", name, err)
		}
	}
	if namen := spalte(t, s.db, `SELECT name FROM categories WHERE name = 'Tagesexkursion'`); len(namen) != 1 {
		t.Error("Tagesexkursion ist weg")
	}
}
