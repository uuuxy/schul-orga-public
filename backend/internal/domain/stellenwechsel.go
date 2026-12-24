// stellenwechsel.go – Eine Änderung am Antrag kann ändern, wen er braucht: Aus der 7G1 wird die 7R1,
// „Presse informieren“ kommt dazu oder fällt weg.
package domain

import "slices"

// Stellenwechsel: wen eine Änderung dazuholt und welche Stellen (Rolle) sie nicht mehr braucht.
type Stellenwechsel struct {
	Dazu []TaskApproval
	Weg  []string
}

// WechselZwischen vergleicht, wen ein Antrag vor und nach der Änderung von sich aus braucht. Wen die
// Schulleitung von Hand beteiligt oder herausgenommen hat, lässt der Wechsel in Ruhe: Es zählt nur,
// was sich zwischen vorher und nachher unterscheidet. Wer schon beteiligt ist, kommt nicht dazu.
func WechselZwischen(vorher, nachher, beteiligt []TaskApproval) Stellenwechsel {
	var w Stellenwechsel
	for _, b := range nachher {
		if !HatStelle(vorher, b.Role) && !HatStelle(beteiligt, b.Role) {
			w.Dazu = append(w.Dazu, b)
		}
	}
	for _, b := range vorher {
		if !HatStelle(nachher, b.Role) {
			w.Weg = append(w.Weg, b.Role)
		}
	}
	return w
}

// HatStelle: Die Stelle dieses Namens ist dabei.
func HatStelle(stellen []TaskApproval, rolle string) bool {
	return slices.ContainsFunc(stellen, func(b TaskApproval) bool { return b.Role == rolle })
}
