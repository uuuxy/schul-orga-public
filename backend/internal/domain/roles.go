// roles.go – Rollendefinitionen.
//
// Definiert Benutzerrollen (Admin, Mitarbeiter, Lehrkraft) als Konstanten. Zweigleitung ist keine
// Rolle, sondern ein Eintrag unter Einstellungen → Abteilungen (zweige.go).
package domain

const (
	RoleAdmin   = "admin"
	RoleTeacher = "teacher"
	// RoleStaff: Mitarbeiter bearbeiten Anträge; Planung und Einstellungen gehören der Administration.
	RoleStaff = "staff"
)
