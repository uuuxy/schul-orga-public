package util

import "testing"

func TestVorjahr(t *testing.T) {
	for jahr, want := range map[string]string{"26/27": "25/26", "00/01": "99/00", "kaputt": "kaputt"} {
		if got := Vorjahr(jahr); got != want {
			t.Errorf("Vorjahr(%q) = %q, want %q", jahr, got, want)
		}
	}
}
