// sitzung.go – Wer angemeldet ist, und wie lange noch.
package domain

import "time"

// Sitzung gehört zum Cookie eines Browsers; in der Datenbank steht davon nur der Hash.
type Sitzung struct {
	Adresse string
	// Rolle aus Einstellungen → Rollen & Rechte, bei jeder Anfrage neu gelesen; ohne Eintrag Lehrkraft.
	Rolle string
	// CSRFHash: Hash des Schlüssels, den das Programm bei jeder Änderung mitschickt.
	CSRFHash string
	Ablauf   time.Time
}
