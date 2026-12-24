// types.go – Wer die Anfrage stellt, und was An- und Abmelden hin- und herschickt.
package auth

import (
	"net/http"

	"schul-orga/backend/internal/domain"
)

// Adresse liefert die Adresse der angemeldeten Person (AuthMiddleware), leer ohne Anmeldung.
func Adresse(r *http.Request) string {
	email, _ := r.Context().Value(CtxUserEmail).(string)
	return email
}

// Person liefert Adresse und Rolle der angemeldeten Person (AuthMiddleware), für die Rechte je
// Antrag (domain.RechteAmAntrag).
func Person(r *http.Request) domain.Person {
	rolle, _ := r.Context().Value(CtxUserRole).(string)
	return domain.Person{Adresse: Adresse(r), Rolle: rolle}
}

// ContextKey: unter welchem Namen die Anmeldung etwas an die Anfrage hängt.
type ContextKey string

const (
	// CtxUserEmail: Adresse der angemeldeten Person.
	CtxUserEmail ContextKey = "user_email"
	// CtxUserRole: ihre Rolle.
	CtxUserRole ContextKey = "user_role"
	// ctxCSRFHash: Hash des Schlüssels, den CSRFProtection prüft.
	ctxCSRFHash ContextKey = "csrf_hash"
)

// Zugangsdaten des Schulkontos; Username ist der Teil vor dem @ oder die ganze Adresse.
type Zugangsdaten struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type AuthCheckResponse struct {
	// Zweigleitung: leitet oder vertritt einen Zweig (Einstellungen → Abteilungen), sieht also „Mein Zweig“.
	Zweigleitung  bool   `json:"zweigleitung,omitempty"`
	Authenticated bool   `json:"authenticated"`
	Role          string `json:"role,omitempty"`
	Email         string `json:"email,omitempty"`
	Kuerzel       string `json:"kuerzel,omitempty"`
	// Domain der Schuladressen (MAIL_DOMAIN), steht auf der Anmeldeseite hinter dem Namen.
	Domain string `json:"domain,omitempty"`
}
