// department.go – Domain-Modell für Schulabteilungen.
//
// Definiert Abteilungen mit ID, Name und Zweig-Zuordnung.
package domain

import "strings"

// Department represents a school branch or department
type Department struct {
	ID           string `json:"id"`            // internal key (unterstufe)
	Name         string `json:"name"`          // display name (Unterstufe)
	ManagerEmail string `json:"manager_email"` // email for approvals
	Description  string `json:"description"`   // optional description
	// Art: „stelle“ (an Anträgen beteiligt) oder „zweig“ (sagt, wer für welche Klassen die
	// Zweigleitung ist).
	Art string `json:"art"`
	// ZurKenntnis: Die Stelle bekommt Anträge zur Kenntnis, statt zustimmen zu müssen.
	ZurKenntnis bool `json:"zur_kenntnis"`
	// Vertretung: bekommt dieselben Mails wie die Person (ManagerEmail) und kann für die Stelle
	// antworten.
	Vertretung string `json:"vertretung_email"`
}

// Rolle ist der Name, unter dem die Abteilung an einem Antrag beteiligt ist und im Verlauf steht.
func (d Department) Rolle() string {
	if d.Art == ArtZweig {
		return "Zweigleitung " + d.Name
	}
	return d.Name
}

// Adressen: an wen Mails für die Abteilung gehen, Person und Vertretung; leer, wenn niemand
// eingetragen ist.
func (d Department) Adressen() []string {
	adressen := []string{}
	for _, a := range []string{d.ManagerEmail, d.Vertretung} {
		if a = strings.TrimSpace(a); a != "" {
			adressen = append(adressen, a)
		}
	}
	return adressen
}

// StelleKalender bekommt die Schultermine für den Schulkalender (Paket kalender).
const StelleKalender = "role_kalender"

// StellePresse bekommt eine Veranstaltung, wenn die Lehrkraft „Presse informieren“ ankreuzt.
const StellePresse = "role_presse"

// StelleZweigleitung steht in den Regeln einer Kategorie für die Zweigleitungen aller Klassen des
// Antrags. Ihre eigene Adresse gilt nur, wenn kein Zweig eine hat.
const StelleZweigleitung = "branch_manager"
