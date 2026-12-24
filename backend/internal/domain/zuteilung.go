package domain

import "time"

// Herkunft einer Zuteilung: vom automatischen Vorschlag oder von der Schulleitung von Hand.
// Ein neuer Vorschlag ersetzt nur Zuteilungen aus dem Vorschlag, nie die von Hand.
const (
	HerkunftVorschlag = "vorschlag"
	HerkunftHand      = "hand"
)

// Zuteilung sagt, dass eine Lehrkraft ein Fach in einer Klasse unterrichtet. Sie ist
// unabhängig vom Wunsch: Es gibt Zuteilungen ohne Wunsch, und eine Zuteilung verändert
// keinen Wunsch. Lehrkräfte sehen Zuteilungen erst, wenn die Planung veröffentlicht ist.
type Zuteilung struct {
	ID          int       `json:"id"`
	SchoolYear  string    `json:"school_year"`
	ClassID     int       `json:"class_id"`
	SubjectID   string    `json:"subject_id"`
	UserID      int       `json:"user_id"`
	UserKuerzel string    `json:"user_kuerzel"`
	Herkunft    string    `json:"herkunft"`
	CreatedAt   time.Time `json:"created_at"`
}

// Vorschlag: was der automatische Vorschlag zuteilt und was er offen lässt (stunden.Vorschlagen).
// Gespeichert wird davon nichts, bevor ihn die Schulleitung übernimmt.
type Vorschlag struct {
	Zuteilungen []Zuteilung   `json:"zuteilungen"`
	Konflikte   []OffeneZelle `json:"konflikte"` // mehrere wünschen es sich gleich stark
	Voll        []OffeneZelle `json:"voll"`      // wer es sich wünscht, hat seine Stunden schon
	Luecken     []OffeneZelle `json:"luecken"`   // niemand wünscht es sich
}

// OffeneZelle: ein Fach in einer Klasse, das noch niemand hat, und wer dafür infrage kommt.
type OffeneZelle struct {
	ClassID   int      `json:"class_id"`
	SubjectID string   `json:"subject_id"`
	Kuerzel   []string `json:"kuerzel"`
}
