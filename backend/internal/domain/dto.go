// dto.go – Data Transfer Objects.
//
// Enthält Strukturen für den Datenaustausch zwischen API und Service-Schicht.
package domain

import "time"

// PublicTaskDTO ist die sichere, bereinigte Darstellung einer Aufgabe
// für öffentliche Endpunkte wie Tracking-Links.
// SICHERHEIT: Diese Struktur schließt sensible Felder wie
// Interne Notizen, Lehrerkürzel und Antragsteller-E-Mail explizit aus.
type PublicTaskDTO struct {
	ID              int        `json:"id"`
	Title           string     `json:"title"`
	Description     string     `json:"description"` // Benötigt für generische Details in der UI
	Status          TaskStatus `json:"status"`
	Category        string     `json:"category"`
	Class           string     `json:"class"`
	DueDate         *time.Time `json:"due_date,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	Details         string     `json:"details"`                    // Benötigt für das Status-Grid
	RejectionReason string     `json:"rejection_reason,omitempty"` // Benötigt für Feedback bei Ablehnung
	// Absichtlich ausgelassen:
	// - TeacherCode (Datenschutz/PII)
	// - RequestorEmail (Datenschutz)
	// - InternalNotes (Nur für Admins)
	// - Links (Sicherheit; es gibt nur Hashes)
}

// ToPublicDTO konvertiert eine vollständige Aufgabe in eine öffentliche Darstellung.
func (t *Task) ToPublicDTO() PublicTaskDTO {
	return PublicTaskDTO{
		ID:              t.ID,
		Title:           t.Title,
		Description:     t.Description,
		Status:          t.Status,
		Category:        t.Category,
		Class:           t.Class,
		DueDate:         t.DueDate,
		CreatedAt:       t.CreatedAt,
		Details:         t.Details,
		RejectionReason: t.RejectionReason,
	}
}

// BeteiligtenTaskDTO ist ein Antrag aus Sicht der Beteiligten: der Lehrkraft, die ihn gestellt
// hat („Meine Anträge"), und der Stellen, die er betrifft (Link aus der Mail). Alle sehen
// denselben Verlauf (Entscheidung vom 09.11.2026), mit Einwänden und Begründungen, dazu das Kürzel
// der Lehrkraft und die Anhänge, aber keine Adressen (Ereignis.Wer wird nicht ausgeliefert) und
// keine internen Notizen.
type BeteiligtenTaskDTO struct {
	PublicTaskDTO
	TeacherCode string       `json:"teacher_code"`
	Attachments []Attachment `json:"attachments"`
	DecisionAt  *time.Time   `json:"decision_at,omitempty"`
	Verlauf     []Ereignis   `json:"verlauf"`
	// Beteiligung: nur für eine Stelle, ihre eigene (Link aus der Mail, „Meine Freigaben“).
	Beteiligung *BeteiligungDTO `json:"beteiligung,omitempty"`
	// Darf: was die Person an ihm darf (RechteAmAntrag), etwa zurückziehen oder antworten.
	Darf []Recht `json:"darf"`
}

// ToBeteiligtenDTO konvertiert einen Antrag in die Sicht der Beteiligten, mit den Rechten r.
func (t *Task) ToBeteiligtenDTO(r Rechte) BeteiligtenTaskDTO {
	verlauf := t.Verlauf
	if verlauf == nil {
		verlauf = []Ereignis{}
	}
	return BeteiligtenTaskDTO{
		PublicTaskDTO: t.ToPublicDTO(), TeacherCode: t.TeacherCode, Attachments: append([]Attachment{}, t.Attachments...),
		DecisionAt: t.DecisionAt, Verlauf: verlauf, Darf: r.Liste(),
	}
}

// FormularDTO ist ein Antrag, wie ihn das Formular zum Bearbeiten braucht: die Angaben samt
// Bestätigungen und Anhängen, ohne Verlauf, Beteiligte und Notizen. Nur für wen ihn bearbeiten
// darf (RechtBearbeiten), also Lehrkraft und Schulleitung.
type FormularDTO struct {
	ID                 int          `json:"id"`
	Category           string       `json:"category"`
	Title              string       `json:"title"`
	Description        string       `json:"description"`
	Class              string       `json:"class"`
	DueDate            *time.Time   `json:"due_date,omitempty"`
	Details            string       `json:"details"`
	TeacherCode        string       `json:"teacher_code"`
	RequestorEmail     string       `json:"requestor_email"`
	ScheduleMatched    bool         `json:"schedule_matched"`
	ComplianceVerified bool         `json:"compliance_verified"`
	Attachments        []Attachment `json:"attachments"`
	// Fassung zählt, wie oft der Antrag geändert wurde. Das Formular schickt sie beim Speichern zurück:
	// Hat ihn inzwischen jemand anderes geändert, passt sie nicht mehr (ErrInzwischenAnders).
	Fassung int `json:"fassung"`
}

// ToFormularDTO gibt dem Formular den Antrag zum Bearbeiten.
func (t *Task) ToFormularDTO() FormularDTO {
	fassung := 0
	for _, e := range t.Verlauf {
		if e.Art == EreignisGeaendert {
			fassung++
		}
	}
	anhaenge := t.Attachments
	if anhaenge == nil {
		anhaenge = []Attachment{}
	}
	return FormularDTO{
		ID: t.ID, Category: t.Category, Title: t.Title, Description: t.Description, Class: t.Class,
		DueDate: t.DueDate, Details: t.Details, TeacherCode: t.TeacherCode, RequestorEmail: t.RequestorEmail,
		ScheduleMatched: t.ScheduleMatched, ComplianceVerified: t.ComplianceVerified, Attachments: anhaenge,
		Fassung: fassung,
	}
}

// BeteiligungDTO ist, was eine Stelle über ihre eigene Beteiligung erfährt: als welche Stelle sie
// gefragt ist, ob sie zustimmen muss (PendingApproval) oder ihn nur zur Kenntnis bekommt
// (Notified), und ihre Antwort (Approved: zugestimmt, Rejected: Einwand).
type BeteiligungDTO struct {
	ID          int        `json:"id"`
	Stelle      string     `json:"stelle"`
	Status      TaskStatus `json:"status"`
	Kommentar   string     `json:"kommentar,omitempty"`
	Beantwortet *time.Time `json:"beantwortet,omitempty"`
}

// ToBeteiligungDTO gibt einer Stelle ihre eigene Beteiligung, ohne Link und Adresse.
func (a *TaskApproval) ToBeteiligungDTO() *BeteiligungDTO {
	return &BeteiligungDTO{ID: a.ID, Stelle: a.Role, Status: a.Status, Kommentar: a.Comment, Beantwortet: a.ResolvedAt}
}
