package domain

import "testing"

// Eine Änderung kommt von der Lehrkraft, die den Antrag gestellt hat, oder von der Schulleitung, ein
// Kommentar auch von einer Stelle; ausgeliefert wird das statt der Adresse.
func TestVonEintragen(t *testing.T) {
	verlauf := []Ereignis{
		{Art: EreignisEingereicht, Wer: "mueller@schule.test"},
		{Art: EreignisGeaendert, Wer: "MUELLER@schule.test"},
		{Art: EreignisGeaendert, Wer: "leitung@schule.test"},
		{Art: EreignisGeaendert},
		{Art: EreignisKommentar, Wer: "leitung@schule.test"},
		{Art: EreignisKommentar, Wer: "hausmeister@schule.test", Stelle: "Hausmeister"},
	}
	VonEintragen(verlauf, "mueller@schule.test")
	for i, want := range []string{"", VonLehrkraft, VonSchulleitung, "", VonSchulleitung, "Hausmeister"} {
		if verlauf[i].Von != want {
			t.Errorf("Eintrag %d (%s): von %q, erwartet %q", i, verlauf[i].Art, verlauf[i].Von, want)
		}
	}
}
