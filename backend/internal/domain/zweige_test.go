package domain

import (
	"slices"
	"testing"
)

func TestZweigeDerKlassen(t *testing.T) {
	faelle := map[string][]string{
		"5a":            {"unterstufe"},
		"6":             {"unterstufe"}, // bei 5 und 6 reicht der Jahrgang
		"7G1":           {"gymnasium"},
		"8 r":           {"realschule"},
		"010H":          {"hauptschule"},
		"Q3":            {"oberstufe"},
		"E-Phase":       {"oberstufe"},
		"12":            {"oberstufe"},
		"ET1, 13T8":     {"oberstufe"}, // die Tutorien der E- und der Q-Phase
		"et 10":         {"oberstufe"},
		"Ethik-AG":      {},
		"5a, 7G1":       {"unterstufe", "gymnasium"}, // vorher zählte nur die erste Klasse
		"8R1/9R2 & 7H":  {"realschule", "hauptschule"},
		"7a":            {}, // ohne Zweig
		"Englisch-AG":   {}, // vorher Oberstufe, weil es mit E beginnt
		"":              {},
		"55, 110, AG 7": {},
	}
	for klassen, erwartet := range faelle {
		if got := ZweigeDerKlassen(klassen); !slices.Equal(got, erwartet) {
			t.Errorf("%q: %v, erwartet %v", klassen, got, erwartet)
		}
	}
}

func TestZweigeDer(t *testing.T) {
	abteilungen := []Department{
		{ID: "gymnasium", Art: ArtZweig, ManagerEmail: "gym@schule.test", Vertretung: "beide@schule.test"},
		{ID: "role_hausmeister", Art: "stelle", ManagerEmail: "haus@schule.test"},
		{ID: "unterstufe", Art: ArtZweig, ManagerEmail: "Beide@schule.test"},
		{ID: "realschule", Art: ArtZweig},
		{ID: StelleZweigleitung, Art: "stelle", ManagerEmail: "alle@schule.test"},
	}
	faelle := []struct {
		name   string
		person Person
		zweige []string
		alle   bool
	}{
		{"Person", Person{Adresse: "gym@schule.test", Rolle: RoleTeacher}, []string{"gymnasium"}, false},
		{"Person und Vertretung", Person{Adresse: "beide@schule.test", Rolle: RoleTeacher}, []string{"unterstufe", "gymnasium"}, false},
		{"andere Stelle", Person{Adresse: "haus@schule.test", Rolle: RoleTeacher}, []string{}, false},
		{"Stelle Zweigleitung", Person{Adresse: "alle@schule.test", Rolle: RoleTeacher}, []string{"unterstufe", "realschule", "gymnasium"}, true},
		{"Schulleitung", Person{Adresse: "leitung@schule.test", Rolle: RoleStaff}, []string{"unterstufe", "realschule", "gymnasium"}, true},
		// Zweige ohne Person haben eine leere Adresse; sie gehören deshalb nicht jedem ohne Adresse.
		{"ohne Adresse", Person{Rolle: RoleTeacher}, []string{}, false},
	}
	for _, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			zweige, alle := ZweigeDer(f.person, abteilungen)
			ids := []string{}
			for _, z := range zweige {
				ids = append(ids, z.ID)
			}
			if !slices.Equal(ids, f.zweige) || alle != f.alle {
				t.Errorf("%v, alle %v; erwartet %v, alle %v", ids, alle, f.zweige, f.alle)
			}
		})
	}
}

func TestKlassenText(t *testing.T) {
	for klassen, erwartet := range map[string]string{KlasseGanzeSchule: "ganze Schule", "7a, 7b": "7a, 7b", "": ""} {
		if got := KlassenText(klassen); got != erwartet {
			t.Errorf("%q: %q, erwartet %q", klassen, got, erwartet)
		}
	}
}
