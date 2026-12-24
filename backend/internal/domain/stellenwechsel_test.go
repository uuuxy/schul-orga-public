package domain

import (
	"slices"
	"testing"
)

// Verglichen wird nur, was die Regeln vor und nach der Änderung sagen. Was die Schulleitung von Hand
// geändert hat, bleibt.
func TestWechselZwischen(t *testing.T) {
	stellen := func(rollen ...string) []TaskApproval {
		liste := []TaskApproval{}
		for _, r := range rollen {
			liste = append(liste, TaskApproval{Role: r})
		}
		return liste
	}
	for _, f := range []struct {
		name                       string
		vorher, nachher, beteiligt []TaskApproval
		dazu, weg                  []string
	}{
		{"anderer Zweig", stellen("Gymnasium", "Technik"), stellen("Realschule", "Technik"), stellen("Gymnasium", "Technik"), []string{"Realschule"}, []string{"Gymnasium"}},
		{"ein Zweig mehr", stellen("Gymnasium"), stellen("Gymnasium", "Realschule"), stellen("Gymnasium"), []string{"Realschule"}, nil},
		{"von Hand schon beteiligt", stellen("Gymnasium"), stellen("Realschule"), stellen("Gymnasium", "Realschule"), nil, []string{"Gymnasium"}},
		{"von Hand herausgenommen", stellen("Gymnasium"), stellen("Gymnasium"), stellen(), nil, nil},
		{"von Hand dazugeholt", stellen("Gymnasium"), stellen("Gymnasium"), stellen("Gymnasium", "Hausmeister"), nil, nil},
	} {
		w := WechselZwischen(f.vorher, f.nachher, f.beteiligt)
		var dazu []string
		for _, b := range w.Dazu {
			dazu = append(dazu, b.Role)
		}
		if !slices.Equal(dazu, f.dazu) || !slices.Equal(w.Weg, f.weg) {
			t.Errorf("%s: dazu %v, weg %v, erwartet %v und %v", f.name, dazu, w.Weg, f.dazu, f.weg)
		}
	}
}
