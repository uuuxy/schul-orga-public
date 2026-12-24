// zeit.go – die Zeitzone der Schule, an einer Stelle.
package util

import (
	"time"
	_ "time/tzdata" // die Zeitzone gehört ins Programm, nicht auf den Server
)

// Zeitzone der Schule: Uhrzeiten in Anträgen, Fristen, Mails und im Kalender-Export meinen sie,
// gleich wo der Server steht. Die Datenbank rechnet in derselben (config.GetDSN).
const Zeitzone = "Europe/Berlin"

// SchulzeitEinstellen macht Zeitzone zur Ortszeit des Programms (time.Local).
func SchulzeitEinstellen() {
	ort, err := time.LoadLocation(Zeitzone)
	if err != nil {
		panic("Zeitzone der Schule: " + err.Error()) // time/tzdata liegt im Programm
	}
	time.Local = ort
}
