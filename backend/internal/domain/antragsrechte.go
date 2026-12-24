// antragsrechte.go – Wer an einem Antrag was sehen und tun darf, an einer Stelle
// (docs/ERLEDIGT.md, Schritt 8, „Rechte je Antrag“).
//
// An einem Antrag ist man auf drei Arten beteiligt: als Lehrkraft, die ihn gestellt hat, als
// Stelle, die er betrifft (eine Beteiligung mit der eigenen Adresse oder der Link aus der Mail),
// und als Schulleitung, die alle Anträge sieht und entscheidet. Wer mehreres ist, hat die Rechte
// von allem. Manches geht nur in bestimmten Phasen: Zurückziehen, antworten, bearbeiten und
// Stellen beteiligen vor der Entscheidung, archivieren danach; an einem zurückgezogenen Antrag
// ändert sich nichts mehr außer Notizen und Kommentaren der Schulleitung. Lehrkraft und Stellen
// kommentieren vor der Entscheidung: Danach sieht niemand mehr nach, ob etwas dazugekommen ist.
//
// Die Schnittstelle prüft hier (tasks.Antragsrecht), das Frontend zeigt seine Knöpfe nach
// denselben Rechten (Feld „darf“), statt sie aus dem Stand abzuleiten. Der Store sichert nur
// noch ab, dass sich der Stand zwischen Prüfen und Schreiben nicht geändert hat, mit den Phasen
// aus antragsphase.go.
package domain

import (
	"errors"
	"slices"
	"strings"
)

// Recht ist etwas, das jemand an einem Antrag tun darf.
type Recht string

const (
	RechtSehen         Recht = "sehen"         // den Antrag samt Verlauf
	RechtIntern        Recht = "intern"        // Notizen, Adressen, Mails und Beteiligungen
	RechtKommentieren  Recht = "kommentieren"  // im Verlauf, für alle Beteiligten
	RechtBearbeiten    Recht = "bearbeiten"    // alle Angaben über das Formular, mit dem er gestellt wurde
	RechtEntscheiden   Recht = "entscheiden"   // genehmigen, ablehnen, umentscheiden, wieder öffnen
	RechtBeteiligen    Recht = "beteiligen"    // Stellen anfragen und entfernen
	RechtArchivieren   Recht = "archivieren"   // ins Archiv legen und herausholen
	RechtZurueckziehen Recht = "zurueckziehen" // den eigenen Antrag
	RechtAntworten     Recht = "antworten"     // als Stelle zustimmen oder Einwand, auch noch einmal anders
)

// Warum ein Recht fehlt. Die Schnittstelle antwortet darauf mit 404, 403 und 409.
var (
	// ErrNichtBeteiligt: Für wen der Antrag nicht da ist, dem sagt die Antwort auch nicht, dass es ihn gibt.
	ErrNichtBeteiligt = errors.New("not involved in this request")
	// ErrKeinRecht: beteiligt, aber nicht so, dass das Recht dazugehört.
	ErrKeinRecht = errors.New("no right for this action")
	// ErrNichtImStand: Das Recht besteht, aber nicht in diesem Stand des Antrags.
	ErrNichtImStand = errors.New("not possible in the current status")
)

// Person ist, wer angemeldet fragt.
type Person struct {
	Adresse string
	Rolle   string
}

// IstSchulleitung: Die Rollen admin und staff sehen alle Anträge und entscheiden.
func IstSchulleitung(rolle string) bool {
	return rolle == RoleAdmin || rolle == RoleStaff
}

// Beteiligt sagt, wie jemand an einem Antrag beteiligt ist.
type Beteiligt struct {
	Lehrkraft    bool           // hat den Antrag gestellt
	Schulleitung bool           // sieht alle Anträge und entscheidet
	Stellen      []TaskApproval // die eigenen Beteiligungen als Stelle
}

// BeteiligtAm stellt fest, wie p am Antrag t beteiligt ist; als Stelle auch, wer sie vertritt. Die Beteiligungen des Antrags müssen
// geladen sein (t.Approvals), sonst fehlen die Rechte als Stelle.
func BeteiligtAm(p Person, t *Task) Beteiligt {
	b := Beteiligt{Schulleitung: IstSchulleitung(p.Rolle)}
	if strings.TrimSpace(p.Adresse) == "" {
		return b
	}
	b.Lehrkraft = strings.EqualFold(p.Adresse, t.RequestorEmail)
	for _, a := range t.Approvals {
		if strings.EqualFold(p.Adresse, a.Email) || strings.EqualFold(p.Adresse, a.Vertretung) {
			b.Stellen = append(b.Stellen, a)
		}
	}
	return b
}

// RechteAmAntrag: was p am Antrag t jetzt darf.
func RechteAmAntrag(p Person, t *Task) Rechte {
	return BeteiligtAm(p, t).Rechte(t.Status)
}

// RechteZumLink: Wer den Link aus der Mail hat, ist die Stelle mit genau dieser Beteiligung.
func RechteZumLink(a TaskApproval, t *Task) Rechte {
	return Beteiligt{Stellen: []TaskApproval{a}}.Rechte(t.Status)
}

// regel: wer ein Recht hat und in welchen Phasen; ein Recht kann mehrere haben.
type regel struct {
	wer    func(Beteiligt) bool
	phasen phase
}

func irgendwie(b Beteiligt) bool    { return b.Lehrkraft || b.Schulleitung || len(b.Stellen) > 0 }
func schulleitung(b Beteiligt) bool { return b.Schulleitung }
func lehrkraft(b Beteiligt) bool    { return b.Lehrkraft }
func lehrkraftOderSchulleitung(b Beteiligt) bool {
	return b.Lehrkraft || b.Schulleitung
}
func mussZustimmen(b Beteiligt) bool {
	return slices.ContainsFunc(b.Stellen, TaskApproval.MussZustimmen)
}

// regeln ist die Tabelle aller Rechte; die Reihenfolge von alleRechte ist die der Liste.
var regeln = map[Recht][]regel{
	RechtSehen:         {{irgendwie, jederzeit}},
	RechtIntern:        {{schulleitung, jederzeit}},
	RechtKommentieren:  {{schulleitung, jederzeit}, {irgendwie, vorEntscheidung}},
	RechtBearbeiten:    {{lehrkraftOderSchulleitung, vorEntscheidung}},
	RechtEntscheiden:   {{schulleitung, vorEntscheidung | entschieden}},
	RechtBeteiligen:    {{schulleitung, vorEntscheidung}},
	RechtArchivieren:   {{schulleitung, entschieden}},
	RechtZurueckziehen: {{lehrkraft, vorEntscheidung}},
	RechtAntworten:     {{mussZustimmen, vorEntscheidung}},
}

var alleRechte = []Recht{
	RechtSehen, RechtIntern, RechtKommentieren, RechtBearbeiten, RechtEntscheiden,
	RechtBeteiligen, RechtArchivieren, RechtZurueckziehen, RechtAntworten,
}

// Rechte: was jemand, der so beteiligt ist, im Stand eines Antrags darf.
type Rechte struct {
	beteiligt Beteiligt
	phase     phase
}

// Rechte im Stand status.
func (b Beteiligt) Rechte(status TaskStatus) Rechte {
	return Rechte{beteiligt: b, phase: phaseVon(status)}
}

// Pruefen sagt, warum ein Recht fehlt (ErrNichtBeteiligt, ErrKeinRecht, ErrNichtImStand), nil,
// wenn es besteht.
func (r Rechte) Pruefen(recht Recht) error {
	if !irgendwie(r.beteiligt) {
		return ErrNichtBeteiligt
	}
	grund := ErrKeinRecht
	for _, g := range regeln[recht] {
		if !g.wer(r.beteiligt) {
			continue
		}
		if g.phasen&r.phase != 0 {
			return nil
		}
		grund = ErrNichtImStand
	}
	return grund
}

// Darf: ob das Recht jetzt besteht.
func (r Rechte) Darf(recht Recht) bool {
	return r.Pruefen(recht) == nil
}

// Liste: alle Rechte, die jetzt bestehen, für das Frontend (Feld „darf“). Nie nil.
func (r Rechte) Liste() []Recht {
	liste := []Recht{}
	for _, recht := range alleRechte {
		if r.Darf(recht) {
			liste = append(liste, recht)
		}
	}
	return liste
}
