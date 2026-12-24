// meldung.go – Wer von einem Ereignis im Verlauf erfährt (docs/ERLEDIGT.md, Schritt 8,
// „Benachrichtigungen folgen dem Protokoll“).
//
// Jedes Ereignis betrifft alle, die den Antrag sehen: die Lehrkraft, die ihn gestellt hat, und
// die beteiligten Stellen (Betroffene). Eine Mail bekommt, wen das Ereignis angeht (mailFuer):
// die Lehrkraft die Bestätigung, die Entscheidung, das Wiederöffnen, Änderungen und Kommentare;
// die Stellen ihre Anfrage und alles, was den Antrag für sie ändert: Entscheidung, Wiederöffnen,
// Zurückziehen, Änderung, Kommentar, an Person und Vertretung. Wer gehandelt hat, bekommt keine
// Mail über das eigene Tun, außer der Bestätigung beim Einreichen und der eigenen Anfrage. Die
// Schulleitung sieht alles im Eingang und bekommt keine Mail.
package domain

import (
	"slices"
	"strings"
)

// Empfang: als wer jemand von einem Ereignis erfährt.
type Empfang uint8

const (
	AlsLehrkraft Empfang = iota + 1
	AlsStelle
)

// Meldung ist eine Mail zu einem Ereignis.
type Meldung struct {
	An     string
	Als    Empfang
	Stelle TaskApproval // bei AlsStelle: ihre Beteiligung
}

// Protokolleintrag ist ein Ereignis mit seiner Nummer im Protokoll und seinem Antrag.
type Protokolleintrag struct {
	Nr     int64
	TaskID int
	Ereignis
}

type stellenwahl uint8

const (
	keineStelle stellenwahl = iota
	dieStelle               // die Stelle, um die es im Ereignis geht
	alleStellen
)

// wen: wer zu einer Art Ereignis eine Mail bekommt.
type wen struct {
	lehrkraft bool
	stellen   stellenwahl
	selbst    bool // auch, wer gehandelt hat
}

// mailFuer: Zustimmung, Einwand und das Entfernen einer Stelle gehen nur die Schulleitung an,
// die es im Eingang sieht; die entfernte Stelle ist nicht mehr beteiligt.
var mailFuer = map[EreignisArt]wen{
	EreignisEingereicht:     {lehrkraft: true, selbst: true},
	EreignisAngefragt:       {stellen: dieStelle, selbst: true},
	EreignisInformiert:      {stellen: dieStelle, selbst: true},
	EreignisGeaendert:       {lehrkraft: true, stellen: alleStellen},
	EreignisGenehmigt:       {lehrkraft: true, stellen: alleStellen},
	EreignisAbgelehnt:       {lehrkraft: true, stellen: alleStellen},
	EreignisWiederGeoeffnet: {lehrkraft: true, stellen: alleStellen},
	EreignisZurueckgezogen:  {stellen: alleStellen},
	EreignisKommentar:       {lehrkraft: true, stellen: alleStellen},
}

// MeldungenZu nennt, wer zum Ereignis e am Antrag t eine Mail bekommt, jede Adresse einmal. Die
// Beteiligungen und der Verlauf müssen geladen sein (t.Approvals, t.Verlauf).
func MeldungenZu(e Ereignis, t *Task) []Meldung {
	regel, ok := mailFuer[e.Art]
	if !ok {
		return nil
	}
	l := meldeliste{regel: regel, wer: e.Wer, gesehen: map[string]bool{}}
	if regel.lehrkraft {
		l.dazu(Meldung{An: t.RequestorEmail, Als: AlsLehrkraft})
	}
	for _, b := range t.Approvals {
		if (regel.stellen == alleStellen && vorherGefragt(b.Role, e, t.Verlauf)) || (regel.stellen == dieStelle && b.Role == e.Stelle) {
			l.dazu(Meldung{An: b.Email, Als: AlsStelle, Stelle: b})
			l.dazu(Meldung{An: b.Vertretung, Als: AlsStelle, Stelle: b})
		}
	}
	return l.meldungen
}

// vorherGefragt: Die Stelle war schon beteiligt, als e geschah. Wer erst mit der Änderung oder danach
// gefragt wurde, sieht mit seiner Anfrage den Antrag, wie er jetzt ist, und braucht keine zweite Mail.
func vorherGefragt(rolle string, e Ereignis, verlauf []Ereignis) bool {
	for _, v := range slices.Backward(verlauf) {
		if v.Stelle == rolle && (v.Art == EreignisAngefragt || v.Art == EreignisInformiert) {
			return v.Zeit == nil || e.Zeit == nil || v.Zeit.Before(*e.Zeit)
		}
	}
	return true
}

// meldeliste sammelt Meldungen ohne leere und doppelte Adressen.
type meldeliste struct {
	regel     wen
	wer       string
	gesehen   map[string]bool
	meldungen []Meldung
}

func (l *meldeliste) dazu(m Meldung) {
	adresse := strings.ToLower(strings.TrimSpace(m.An))
	if adresse == "" || l.gesehen[adresse] || (!l.regel.selbst && strings.EqualFold(adresse, strings.TrimSpace(l.wer))) {
		return
	}
	l.gesehen[adresse] = true
	l.meldungen = append(l.meldungen, m)
}

// Betroffene sind alle, die den Antrag sehen und von jedem Ereignis live erfahren: die Lehrkraft
// und die Stellen, jede Adresse einmal, klein geschrieben. Die Schulleitung sieht ohnehin alles.
func Betroffene(t *Task) []string {
	l := meldeliste{regel: wen{selbst: true}, gesehen: map[string]bool{}}
	l.dazu(Meldung{An: t.RequestorEmail})
	for _, b := range t.Approvals {
		l.dazu(Meldung{An: b.Email})
		l.dazu(Meldung{An: b.Vertretung})
	}
	adressen := make([]string, 0, len(l.meldungen))
	for _, m := range l.meldungen {
		adressen = append(adressen, strings.ToLower(strings.TrimSpace(m.An)))
	}
	return adressen
}
