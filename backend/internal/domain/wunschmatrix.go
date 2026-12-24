// wunschmatrix.go – Die Planungsmatrix: Klassen, Fächer, Stundentafel und Wünsche.
package domain

// Subject ist ein Unterrichtsfach oder eine Sonderrolle wie die Klassenleitung.
type Subject struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	IsSpecialRole bool   `json:"is_special_role"`
}

// Fachzuordnung: Die Lehrkraft mit diesem Kürzel unterrichtet das Fach (Import der Fächer).
type Fachzuordnung struct {
	Kuerzel string
	FachID  string
}

// Class ist eine Schulklasse oder, in der Oberstufe, eine Spalte mit Kursen (oberstufe.go).
type Class struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	GradeLevel int    `json:"grade_level"`
	SchoolType string `json:"school_type"`
}

// CurriculumHour repräsentiert einen Stundentafel-Eintrag pro Jahrgang/Zweig/Fach.
type CurriculumHour struct {
	Grade        int    `json:"grade"`
	Branch       string `json:"branch"`
	SubjectID    string `json:"subject_id"`
	HoursPerWeek int    `json:"hours_per_week"`
}

// Wish: Eine Lehrkraft möchte ein Fach in einer Klasse unterrichten, mit einer von drei Stufen
// (1 „Sehr gern“ bis 3 „Wenn nötig“).
type Wish struct {
	ID          int    `json:"id"`
	UserID      int    `json:"user_id"`
	UserKuerzel string `json:"user_kuerzel"`
	ClassID     int    `json:"class_id"`
	SubjectID   string `json:"subject_id"`
	Priority    int    `json:"priority"`
	SchoolYear  string `json:"school_year"`
}

// MatrixData fasst alle notwendigen Daten für die Matrix zusammen. StundenJeZelle kommt aus
// der einen Stundenquelle (Paket stunden): „Klassen-ID-Fach“ → Wochenstunden. Stundentafel und
// Kurse bleiben im Server, sonst rechnete die Oberfläche daraus ein zweites Mal.
type MatrixData struct {
	Classes         []Class          `json:"classes"`
	Subjects        []Subject        `json:"subjects"`
	CurriculumHours []CurriculumHour `json:"-"`
	Kurse           []Kurs           `json:"-"`
	StundenJeZelle  map[string]int   `json:"stunden_je_zelle"`
}
