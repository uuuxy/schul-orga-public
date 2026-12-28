// auth_login.go – Anmelden mit dem Schulkonto: Der Mailserver der Schule prüft das Passwort (IMAP).
package auth

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"schul-orga/backend/internal/api/common"
	"schul-orga/backend/internal/schulkonto"
)

// IMAPLogin meldet mit Benutzername und Passwort des Schulkontos an. Wer das ist, fragt die
// Oberfläche danach mit /auth/check.
func (h *Handler) IMAPLogin(w http.ResponseWriter, r *http.Request) {
	zugang, ok := common.Lies[Zugangsdaten](w, r)
	if !ok || h.zuVieleVersuche(w, r, zugang.Username) {
		return
	}
	ctx, abbrechen := context.WithTimeout(r.Context(), anmeldenHoechstens)
	defer abbrechen()
	gehen, ok := h.schlange.anstellen(ctx, h.vonWo(r))
	if !ok {
		mailserverAntwortetNicht(w, errors.New("zu viele Anmeldungen zugleich von einer Adresse"))
		return
	}
	defer gehen()
	if h.zuVieleFalsche(w, r) {
		return
	}
	email, err := h.pruefeZugang(ctx, zugang)
	if errors.Is(err, schulkonto.ErrMailserver) {
		mailserverAntwortetNicht(w, err)
		return
	}
	if err != nil {
		h.falschesPasswort(r)
		// Ohne Benutzernamen: In diesem Feld landet auch mal ein Passwort.
		slog.Warn("Anmeldung am Mailserver der Schule fehlgeschlagen", "error", err)
		common.RespondError(w, http.StatusUnauthorized, "Anmeldung fehlgeschlagen. Bitte prüfen Sie Benutzername und Passwort.")
		return
	}
	h.einlassen(w, r, strings.ToLower(email)) // „Weber“ und „weber“ sind eine Person
}

func mailserverAntwortetNicht(w http.ResponseWriter, grund error) {
	slog.Error("Anmeldung nicht möglich", "error", grund)
	common.RespondError(w, http.StatusServiceUnavailable, "Die Anmeldung geht gerade nicht, weil der Mailserver der Schule nicht antwortet. Bitte versuchen Sie es in ein paar Minuten noch einmal.")
}

// einlassen beginnt die Sitzung. Ein Postfach der Schule allein genügt nicht, das haben vielleicht
// auch Schülerinnen und Schüler: Hinein darf, wer in Schul-Orga eingetragen ist.
func (h *Handler) einlassen(w http.ResponseWriter, r *http.Request, email string) {
	eingetragen, err := h.hatZugang(r.Context(), email)
	if err == nil && !eingetragen {
		slog.Warn("Anmeldung abgelehnt, nicht eingetragen", "email", email)
		common.RespondError(w, http.StatusForbidden, "Ihr Passwort stimmt, aber Sie sind in Schul-Orga noch nicht eingetragen. Bitte wenden Sie sich an die Schulleitung.")
		return
	}
	if err == nil {
		err = h.sitzungBeginnen(w, r, email)
	}
	if err != nil {
		common.Gescheitert(w, err, "Die Anmeldung konnte nicht gespeichert werden.")
		return
	}
	slog.Info("Angemeldet", "email", email)
	common.Erledigt(w)
}

// hatZugang: In der Entwicklung und in den Tests (DISABLE_AUTH) darf jeder Name hinein.
func (h *Handler) hatZugang(ctx context.Context, email string) (bool, error) {
	if h.config.Security.DisableAuth {
		return true, nil
	}
	return h.store.HatZugang(ctx, email)
}

// pruefeZugang fragt den Mailserver der Schule und liefert die Adresse. In der Entwicklung und in den
// Tests (DISABLE_AUTH, in der Produktion startet der Server so nicht) gilt jeder Name.
func (h *Handler) pruefeZugang(ctx context.Context, z Zugangsdaten) (string, error) {
	if h.config.Security.DisableAuth {
		slog.Info("DISABLE_AUTH: Anmeldung ohne Prüfung")
		if strings.Contains(z.Username, "@") {
			return z.Username, nil
		}
		return z.Username + "@" + h.schuldomain(), nil
	}
	return h.pruefen(ctx, z.Username, z.Password)
}

// schuldomain steht in den Adressen der Schule hinter dem @. Ohne Mailserver (DISABLE_AUTH) ist es
// eine, die es im Internet nicht geben kann.
func (h *Handler) schuldomain() string {
	if h.config.Security.DisableAuth {
		return "schule.test"
	}
	return h.config.Email.MailDomain
}
