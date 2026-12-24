package domain

import "slices"

// Die Antragsarten mit eigenem Formular (frontend/src/lib/logic/formulararten.ts). Ihr Name verbindet
// Kategorie, Formular und Prüfung, deshalb steht er fest. Alle anderen Arten legt die Schule an.
const (
	ArtTagesexkursion    = "Tagesexkursion"
	ArtVeranstaltung     = "Veranstaltung"
	ArtWeihnachtsfeier   = "Weihnachtsfeier"
	ArtRaumaenderung     = "Raumänderung"
	ArtMitteilung        = "Mitteilung an die Planung"
	ArtUnterrichtsbesuch = "Unterrichtsbesuch"
)

// HatFormular: ob die Antragsart ein eigenes Formular hat.
func HatFormular(art string) bool {
	return slices.Contains([]string{ArtTagesexkursion, ArtVeranstaltung, ArtWeihnachtsfeier, ArtRaumaenderung, ArtMitteilung, ArtUnterrichtsbesuch}, art)
}
