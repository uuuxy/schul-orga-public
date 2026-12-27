// antragsphase.go – Die Phasen eines Antrags: vor der Entscheidung, entschieden, zurückgezogen.
// Die Rechte je Antrag (antragsrechte.go) hängen an ihnen, und der Store sichert mit denselben
// Listen ab, dass sich der Stand zwischen Prüfen und Schreiben nicht geändert hat.
package domain

import "slices"

// VorDerEntscheidung: die Stände, in denen über einen Antrag noch nicht entschieden ist.
var VorDerEntscheidung = []TaskStatus{StatusOpen, StatusPendingApproval}

// Entschieden: die Stände nach der Entscheidung der Schulleitung.
var Entschieden = []TaskStatus{StatusApproved, StatusRejected}

// GleichEntschieden: Beide Stände sagen über die Entscheidung dasselbe. Ob vor ihr noch eine Stelle
// antworten muss, ist dabei gleich.
func (s TaskStatus) GleichEntschieden(o TaskStatus) bool {
	return s == o || !slices.Contains(Entschieden, s) && !slices.Contains(Entschieden, o)
}

// ZustimmungNoetig: die Stände einer Beteiligung, die zustimmen muss, ob sie schon geantwortet
// hat oder nicht. Wer den Antrag nur zur Kenntnis bekommt (Notified), antwortet nicht.
var ZustimmungNoetig = []TaskStatus{StatusPendingApproval, StatusApproved, StatusRejected}

// OhneAntwort: die Stände einer Beteiligung, die noch nicht geantwortet hat oder nicht antworten muss.
var OhneAntwort = []TaskStatus{StatusPendingApproval, StatusNotified}

// MussZustimmen: Die Beteiligung wartet auf Zustimmung oder hat schon geantwortet.
func (a TaskApproval) MussZustimmen() bool {
	return slices.Contains(ZustimmungNoetig, a.Status)
}

// phase: vor der Entscheidung, entschieden oder zurückgezogen; als Bits, damit eine Regel
// mehrere nennen kann. Ein unbekannter Stand lässt sich nur noch ansehen.
type phase uint8

const (
	vorEntscheidung phase = 1 << iota
	entschieden
	zurueckgezogen
	unbekannt
	jederzeit = ^phase(0)
)

func phaseVon(s TaskStatus) phase {
	switch {
	case slices.Contains(VorDerEntscheidung, s):
		return vorEntscheidung
	case slices.Contains(Entschieden, s):
		return entschieden
	case s == StatusWithdrawn:
		return zurueckgezogen
	}
	return unbekannt
}
