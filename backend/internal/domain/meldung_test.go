package domain

import (
	"slices"
	"testing"
	"time"
)

// antragMitVielenStellen: Hausmeister muss zustimmen und hat eine Vertretung, Technik bekommt ihn
// zur Kenntnis, eine alte Zeile kennt ihre Adresse nicht.
func antragMitVielenStellen() *Task {
	return &Task{RequestorEmail: "Mueller@schule.test", Approvals: []TaskApproval{
		{Role: "Hausmeister", Email: "hausmeister@schule.test", Vertretung: "vertretung@schule.test", Status: StatusPendingApproval},
		{Role: "Technik", Email: "technik@schule.test", Status: StatusNotified},
		{Role: "Zweigleitung", Email: "", Status: StatusPendingApproval},
	}}
}

func empfaengerVon(meldungen []Meldung) []string {
	var an []string
	for _, m := range meldungen {
		an = append(an, m.An)
	}
	return an
}

func TestMeldungenZu(t *testing.T) {
	faelle := []struct {
		name string
		e    Ereignis
		an   []string
	}{
		{"Bestätigung auch an die, die einreicht", Ereignis{Art: EreignisEingereicht, Wer: "mueller@schule.test"}, []string{"Mueller@schule.test"}},
		{"Anfrage nur an die angefragte Stelle", Ereignis{Art: EreignisAngefragt, Stelle: "Hausmeister", Wer: "leitung@schule.test"}, []string{"hausmeister@schule.test", "vertretung@schule.test"}},
		{"Zur Kenntnis nur an die informierte Stelle", Ereignis{Art: EreignisInformiert, Stelle: "Technik"}, []string{"technik@schule.test"}},
		{"Entscheidung an Lehrkraft und alle Stellen", Ereignis{Art: EreignisGenehmigt, Wer: "leitung@schule.test"}, []string{"Mueller@schule.test", "hausmeister@schule.test", "vertretung@schule.test", "technik@schule.test"}},
		{"Zurückziehen an die Stellen, nicht an die Lehrkraft selbst", Ereignis{Art: EreignisZurueckgezogen, Wer: "MUELLER@schule.test"}, []string{"hausmeister@schule.test", "vertretung@schule.test", "technik@schule.test"}},
		{"Kommentar nicht an den, der ihn schreibt", Ereignis{Art: EreignisKommentar, Wer: "technik@schule.test"}, []string{"Mueller@schule.test", "hausmeister@schule.test", "vertretung@schule.test"}},
		{"Zustimmung sieht die Schulleitung im Eingang", Ereignis{Art: EreignisZugestimmt, Stelle: "Hausmeister"}, nil},
		{"Entfernte Stelle ist nicht mehr beteiligt", Ereignis{Art: EreignisStelleEntfernt, Stelle: "Technik"}, nil},
	}
	for _, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			if got := empfaengerVon(MeldungenZu(f.e, antragMitVielenStellen())); !slices.Equal(got, f.an) {
				t.Errorf("an %v, erwartet %v", got, f.an)
			}
		})
	}
}

// Wer Lehrkraft und Stelle zugleich ist, bekommt eine Mail, als Lehrkraft.
func TestMeldungenZuJedeAdresseEinmal(t *testing.T) {
	antrag := antragMitVielenStellen()
	antrag.Approvals[0].Email = "mueller@SCHULE.test"
	got := MeldungenZu(Ereignis{Art: EreignisWiederGeoeffnet, Wer: "leitung@schule.test"}, antrag)
	if len(got) != 3 || got[0].Als != AlsLehrkraft || got[1].An != "vertretung@schule.test" || got[2].Stelle.Role != "Technik" {
		t.Errorf("Meldungen: %+v", got)
	}
}

// Eine Änderung holt eine Stelle dazu: Sie bekommt ihre Anfrage, nicht auch noch „Geändert“. Ereignisse
// einer Transaktion haben dieselbe Zeit.
func TestMeldungenZuNurWerVorherGefragtWar(t *testing.T) {
	frueher, jetzt := time.Now().Add(-time.Hour), time.Now()
	antrag := antragMitVielenStellen()
	antrag.Verlauf = []Ereignis{
		{Art: EreignisAngefragt, Stelle: "Hausmeister", Zeit: &frueher},
		{Art: EreignisInformiert, Stelle: "Technik", Zeit: &frueher},
		{Art: EreignisGeaendert, Zeit: &jetzt},
		{Art: EreignisInformiert, Stelle: "Technik", Zeit: &jetzt}, // wieder beteiligt
	}
	if got := empfaengerVon(MeldungenZu(antrag.Verlauf[2], antrag)); !slices.Equal(got, []string{"Mueller@schule.test", "hausmeister@schule.test", "vertretung@schule.test"}) {
		t.Errorf("Änderung an %v", got)
	}
	if got := empfaengerVon(MeldungenZu(antrag.Verlauf[3], antrag)); !slices.Equal(got, []string{"technik@schule.test"}) {
		t.Errorf("Anfrage an %v", got)
	}
	spaeter := jetzt.Add(time.Minute)
	if got := MeldungenZu(Ereignis{Art: EreignisKommentar, Zeit: &spaeter}, antrag); len(got) != 4 {
		t.Errorf("Ein späterer Kommentar geht an alle: %+v", got)
	}
}

func TestBetroffene(t *testing.T) {
	got := Betroffene(antragMitVielenStellen())
	want := []string{"mueller@schule.test", "hausmeister@schule.test", "vertretung@schule.test", "technik@schule.test"}
	if !slices.Equal(got, want) {
		t.Errorf("Betroffene %v, erwartet %v", got, want)
	}
}

// Jede Art Ereignis ist bedacht: Entweder sie hat eine Regel, oder sie geht bewusst nur die
// Schulleitung an.
func TestMailFuerKenntJedeArt(t *testing.T) {
	nurSchulleitung := []EreignisArt{EreignisZugestimmt, EreignisEinwand, EreignisStelleEntfernt}
	for _, art := range []EreignisArt{EreignisEingereicht, EreignisAngefragt, EreignisInformiert, EreignisZugestimmt,
		EreignisEinwand, EreignisStelleEntfernt, EreignisGeaendert, EreignisGenehmigt, EreignisAbgelehnt,
		EreignisWiederGeoeffnet, EreignisZurueckgezogen, EreignisKommentar} {
		if _, ok := mailFuer[art]; ok == slices.Contains(nurSchulleitung, art) {
			t.Errorf("%s: Regel %v, nur Schulleitung %v", art, ok, slices.Contains(nurSchulleitung, art))
		}
	}
}
