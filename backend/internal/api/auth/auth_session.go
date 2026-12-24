// auth_session.go – Sitzungen: anlegen, verlängern, beenden, und sagen, wer angemeldet ist.
package auth

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"schul-orga/backend/internal/api/common"
	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/util"
)

// sitzungBeginnen meldet eine Person an: Sitzung in der Datenbank, Cookies im Browser.
func (h *Handler) sitzungBeginnen(w http.ResponseWriter, r *http.Request, adresse string) error {
	token, csrf := rand.Text(), rand.Text()
	if err := h.store.SaveSession(r.Context(), token, csrf, adresse, time.Now().Add(h.config.Security.SessionTTL)); err != nil {
		return err
	}
	h.cookiesSetzen(w, r, token, csrf, h.config.Security.SessionTTL)
	return nil
}

// cookiesSetzen: „session“ kennt nur der Server, „csrf_token“ liest die Oberfläche und schickt es mit
// jeder Änderung zurück. Eine Dauer unter null löscht beide.
func (h *Handler) cookiesSetzen(w http.ResponseWriter, r *http.Request, token, csrf string, dauer time.Duration) {
	for _, c := range []struct {
		name, wert string
		nurServer  bool
	}{{"session", token, true}, {"csrf_token", csrf, false}} {
		http.SetCookie(w, &http.Cookie{
			Name: c.name, Value: c.wert, Path: "/", MaxAge: int(dauer.Seconds()),
			HttpOnly: c.nurServer, Secure: h.nurHTTPS(r), SameSite: http.SameSiteLaxMode,
		})
	}
}

// nurHTTPS: Kam die Anfrage verschlüsselt? In der Produktion immer, auch wenn sie hinter dem Proxy als
// HTTP ankommt.
func (h *Handler) nurHTTPS(r *http.Request) bool {
	return util.IsProduction(h.config.Security.Env) || r.TLS != nil ||
		(h.config.Security.TrustProxy && r.Header.Get("X-Forwarded-Proto") == "https")
}

// sitzung liest die Sitzung zum Cookie der Anfrage; sql.ErrNoRows, wenn niemand angemeldet ist.
func (h *Handler) sitzung(r *http.Request) (domain.Sitzung, error) {
	cookie, err := r.Cookie("session")
	if err != nil {
		return domain.Sitzung{}, sql.ErrNoRows
	}
	return h.store.GetSession(r.Context(), cookie.Value)
}

// verlaengern: Wer das Programm benutzt, bleibt angemeldet. Ist die halbe Zeit um, beginnt sie von
// vorn; so läuft eine Sitzung nur ab, wenn niemand sie benutzt, nie mitten in einem Antrag. Wer nicht
// mehr eingetragen ist, wird nicht verlängert und ist spätestens nach ihrer Dauer draußen.
func (h *Handler) verlaengern(w http.ResponseWriter, r *http.Request, s domain.Sitzung) {
	dauer := h.config.Security.SessionTTL
	token, err := r.Cookie("session")
	csrf, fehlt := r.Cookie("csrf_token")
	if err != nil || fehlt != nil || time.Until(s.Ablauf) > dauer/2 {
		return
	}
	if eingetragen, err := h.hatZugang(r.Context(), s.Adresse); err != nil || !eingetragen {
		return
	}
	if err := h.store.ExtendSession(r.Context(), token.Value, time.Now().Add(dauer)); err != nil {
		slog.Warn("Sitzung nicht verlängert, sie läuft wie bisher ab", "error", err)
		return
	}
	h.cookiesSetzen(w, r, token.Value, csrf.Value, dauer)
}

// Logout beendet die Sitzung und löscht ihre Cookies.
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie("session"); err == nil {
		if err := h.store.DeleteSession(r.Context(), cookie.Value); err != nil {
			slog.Warn("Sitzung nicht gelöscht, sie läuft von selbst ab", "error", err)
		}
	}
	h.cookiesSetzen(w, r, "", "", -time.Second)
	common.Erledigt(w)
}

// CheckAuth sagt der Oberfläche, ob jemand angemeldet ist, und wer (GET /api/auth/check).
func (h *Handler) CheckAuth(w http.ResponseWriter, r *http.Request) {
	s, err := h.sitzung(r)
	if errors.Is(err, sql.ErrNoRows) {
		common.RespondJSON(w, http.StatusOK, AuthCheckResponse{Domain: h.schuldomain()})
		return
	}
	if err != nil {
		nichtPruefbar(w, err)
		return
	}
	h.verlaengern(w, r, s)
	common.RespondJSON(w, http.StatusOK, AuthCheckResponse{
		Authenticated: true,
		Role:          s.Rolle,
		Email:         s.Adresse,
		Kuerzel:       h.kuerzel(r.Context(), s.Adresse),
		Zweigleitung:  h.istZweigleitung(r.Context(), s.Adresse),
		Domain:        h.schuldomain(),
	})
}

// nichtPruefbar: Die Datenbank antwortet nicht. Ein 401 meldete alle ab, deshalb 503.
func nichtPruefbar(w http.ResponseWriter, err error) {
	slog.Error("Sitzung nicht lesbar", "error", err)
	common.RespondError(w, http.StatusServiceUnavailable, "Der Server ist gerade nicht bereit. Bitte versuchen Sie es gleich noch einmal.")
}

// kuerzel der Lehrkraft, leer für alle, die nicht zum Kollegium gehören.
func (h *Handler) kuerzel(ctx context.Context, email string) string {
	l, err := h.store.GetLehrkraft(ctx, email)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		slog.Warn("Kollegium nicht lesbar, die Anmeldung gilt ohne Kürzel", "error", err)
	}
	return l.Kuerzel
}

// istZweigleitung: ob die Adresse einen Zweig leitet oder vertritt. Ohne Antwort der Datenbank fehlt
// nur der Weg zu „Mein Zweig“, die Anmeldung gilt trotzdem.
func (h *Handler) istZweigleitung(ctx context.Context, email string) bool {
	abteilungen, err := h.store.GetDepartments(ctx)
	if err != nil {
		slog.Warn("Abteilungen nicht lesbar, „Mein Zweig“ fehlt in der Navigation", "error", err)
		return false
	}
	zweige, _ := domain.ZweigeDer(domain.Person{Adresse: email}, abteilungen)
	return len(zweige) > 0
}
