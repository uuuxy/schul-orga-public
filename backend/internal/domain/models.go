// models.go – Kern-Domain-Modelle.
//
// Enthält Task, User, Session, Approval und weitere zentrale Entitäten.
package domain

import "time"

// TaskStatus repräsentiert den Lebenszyklus-Zustand eines Antrags.
type TaskStatus string

const (
	StatusOpen            TaskStatus = "Open"
	StatusApproved        TaskStatus = "Approved"
	StatusRejected        TaskStatus = "Rejected"
	StatusPendingApproval TaskStatus = "PendingApproval"
	StatusNotified        TaskStatus = "Notified"
	// StatusWithdrawn: von der antragstellenden Lehrkraft zurückgezogen, bevor
	// entschieden wurde. Solche Anträge liegen im Archiv.
	StatusWithdrawn TaskStatus = "Withdrawn"
)

// Task beschreibt einen von einer Lehrkraft eingereichten Antrag.
type Task struct {
	ID                 int            `json:"id"`
	Title              string         `json:"title"`
	Description        string         `json:"description"`
	Class              string         `json:"class"` // mehrere mit Komma: „7G, 7R“
	TeacherCode        string         `json:"teacher_code"`
	Category           string         `json:"category"`
	RequestorEmail     string         `json:"requestor_email"`
	Status             TaskStatus     `json:"status"`
	DueDate            *time.Time     `json:"due_date"`
	CreatedAt          time.Time      `json:"created_at"`
	DecisionAt         *time.Time     `json:"decision_at,omitempty"`
	Details            string         `json:"details,omitempty"`
	ScheduleMatched    bool           `json:"schedule_matched"`
	ComplianceVerified bool           `json:"compliance_verified"`
	RejectionReason    string         `json:"rejection_reason,omitempty"`
	ArchivedAt         *time.Time     `json:"archived_at,omitempty"`
	InternalNotes      string         `json:"internal_notes,omitempty"`
	TrackingToken      string         `json:"-"`
	Einreichung        string         `json:"einreichung,omitempty"` // nur beim Einreichen, siehe domain.ErrSchonEingereicht
	Fassung            int            `json:"fassung,omitempty"`     // nur beim Ändern, siehe FormularDTO
	PendingApprovals   int            `json:"pending_approvals"`
	CalendarExportedAt *time.Time     `json:"calendar_exported_at,omitempty"`
	Approvals          []TaskApproval `json:"approvals,omitempty"`
	Verlauf            []Ereignis     `json:"verlauf,omitempty"`
	Attachments        []Attachment   `json:"attachments,omitempty"`
	// Darf: was die Person, die ihn abruft, an ihm darf (domain.RechteAmAntrag).
	Darf []Recht `json:"darf,omitempty"`
}

// Attachment repräsentiert eine zu einer Aufgabe hochgeladene Datei.
type Attachment struct {
	ID        int       `json:"id"`
	TaskID    int       `json:"task_id"`
	Filename  string    `json:"filename"`
	Path      string    `json:"-"`   // Interner Pfad, nicht exponiert
	Von       string    `json:"-"`   // wer sie hochgeladen hat
	URL       string    `json:"url"` // holt die Datei, für alle, die den Antrag sehen dürfen
	FileType  string    `json:"file_type"`
	CreatedAt time.Time `json:"created_at"`
}

// TaskApproval repräsentiert einen sekundären Genehmigungsschritt (z.B. Hausmeister, IT).
type TaskApproval struct {
	ID         int        `json:"id"`
	TaskID     int        `json:"task_id"`
	Role       string     `json:"role"`
	Email      string     `json:"email"`
	Vertretung string     `json:"vertretung,omitempty"` // bekommt dieselben Mails, kann antworten
	Status     TaskStatus `json:"status"`
	Token      string     `json:"-"`
	CreatedAt  time.Time  `json:"created_at"`
	ExpiresAt  *time.Time `json:"-"`
	ResolvedAt *time.Time `json:"resolved_at,omitempty"`
	Comment    string     `json:"comment,omitempty"`
	// MailAbgelehnt: Die letzte Mail an die Person kam nicht an, die Adresse stimmt wohl nicht.
	MailAbgelehnt bool `json:"mail_abgelehnt,omitempty"`
}

// Freigabe ist ein Antrag, an dem eine Stelle beteiligt ist, mit ihrer Beteiligung („Meine Freigaben“).
type Freigabe struct {
	Antrag      Task
	Beteiligung TaskApproval
}

// Category gruppiert Aufgaben mit einer Bezeichnung und einer Farbe.
type Category struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
	// Stellen: die Stellen (departments.id), die ein Antrag dieser Kategorie von Anfang an
	// braucht (Regeln je Kategorie, Schritt 8).
	Stellen []string `json:"stellen,omitempty"`
	// Schultermin: Anträge dieser Kategorie kommen in den Kalender-Export (genehmigte), unter
	// „Termine nach Zweig“ und in die Übersicht der Zweigleitung.
	Schultermin bool `json:"schultermin"`
	// EigenesFormular: Name und Kategorie bleiben, wie sie sind (HatFormular).
	EigenesFormular bool `json:"eigenes_formular"`
}

// Mail ist eine E-Mail in der Warteschlange.
type Mail struct {
	ID       int
	An       string
	Betreff  string
	HTML     string
	Text     string
	TaskID   *int // der Antrag, zu dem sie gehört
	Versuche int  // gescheitert bisher
	Erstellt time.Time
}

// MailFrist: So lange versucht es der Server mit einer Mail. Fällt das Versandkonto übers Wochenende
// aus, geht am Montag alles noch hinaus.
const MailFrist = 4 * 24 * time.Hour

// Mailstau: wie viele Mails liegen geblieben sind und seit wann. Läuft der Versand, sind es null.
type Mailstau struct {
	Anzahl int        `json:"anzahl"`
	Seit   *time.Time `json:"seit"`
}
