package domain

import "time"

// LehrkraftStunden: was eine Lehrkraft für ein Schuljahr zu ihren Stunden angibt. Das Deputat
// fehlt (nil), solange sie es nicht angegeben hat. Grund ist der Freitext zur Reduzierung.
type LehrkraftStunden struct {
	Deputat     *float64 `json:"deputat"`
	Reduzierung float64  `json:"reduzierung"`
	Grund       string   `json:"grund"`
}

// Sonstiges: die übrigen Angaben der Einsatzwünsche. Hinweis liest nur die Schulleitung, dort
// stehen auch Ausschlüsse („bitte nicht die 7b“), nie in der Matrix (docs/OFFEN.md).
type Sonstiges struct {
	Klassenleitung string `json:"klassenleitung"` // „Fortsetzung“, „Neu“, „Keine“ oder leer
	AGs            string `json:"ags"`
	Aufsichten     string `json:"aufsichten"`
	Stundenplan    string `json:"stundenplan"` // Wünsche zum Stundenplan, etwa ein freier Tag
	Hinweis        string `json:"hinweis"`
}

// Einsatzwuensche: alles, was eine Lehrkraft außer ihren Wünschen in der Matrix angibt.
type Einsatzwuensche struct {
	LehrkraftStunden
	Sonstiges
	AbgegebenAm *time.Time `json:"abgegeben_am"`
}
