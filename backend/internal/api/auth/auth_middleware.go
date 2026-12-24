// auth_middleware.go – Wer weiterkommt: Angemeldete, nur mit dem eigenen CSRF-Schlüssel, und je nach
// Seite nur Mitarbeiter oder Administratoren.
package auth

import (
	"context"
	"crypto/subtle"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"

	"schul-orga/backend/internal/api/common"
	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/util"
)

// AuthMiddleware lässt nur Angemeldete durch und legt Adresse, Rolle und CSRF-Hash in den Kontext.
func (h *Handler) AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodOptions {
			next.ServeHTTP(w, r)
			return
		}
		s, err := h.sitzung(r)
		if errors.Is(err, sql.ErrNoRows) {
			common.RespondError(w, http.StatusUnauthorized, "Bitte melden Sie sich an.")
			return
		}
		if err != nil {
			nichtPruefbar(w, err)
			return
		}
		h.verlaengern(w, r, s)
		ctx := context.WithValue(r.Context(), CtxUserEmail, s.Adresse)
		ctx = context.WithValue(ctx, CtxUserRole, s.Rolle)
		ctx = context.WithValue(ctx, ctxCSRFHash, s.CSRFHash)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// CSRFProtection lässt Änderungen nur mit dem Schlüssel der Sitzung zu; sie läuft nach
// AuthMiddleware. Das Programm liest ihn aus dem Cookie und schickt ihn als Kopfzeile mit, eine
// fremde Seite kann das nicht.
func (h *Handler) CSRFProtection(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if nurLesen(r.Method) || csrfStimmt(r) {
			next.ServeHTTP(w, r)
			return
		}
		slog.Warn("CSRF-Schlüssel fehlt oder passt nicht", "method", r.Method, "path", util.RedactPath(r.URL.Path))
		common.RespondError(w, http.StatusForbidden, "Das ließ sich nicht zuordnen. Bitte laden Sie die Seite neu und versuchen Sie es noch einmal.")
	})
}

func csrfStimmt(r *http.Request) bool {
	cookie, err := r.Cookie("csrf_token")
	kopf := r.Header.Get("X-CSRF-Token")
	hash, _ := r.Context().Value(ctxCSRFHash).(string)
	return err == nil && kopf != "" && hash != "" &&
		subtle.ConstantTimeCompare([]byte(cookie.Value), []byte(kopf)) == 1 &&
		subtle.ConstantTimeCompare([]byte(util.HashToken(kopf)), []byte(hash)) == 1
}

func nurLesen(methode string) bool {
	return methode == http.MethodGet || methode == http.MethodHead || methode == http.MethodOptions
}

// NurAdministration lässt nur Administratoren durch.
func (h *Handler) NurAdministration(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if Person(r).Rolle != domain.RoleAdmin {
			common.RespondError(w, http.StatusForbidden, "Das dürfen nur Administratoren.")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// NurSchulleitung lässt nur die Schulleitung durch (domain.IstSchulleitung): für alles,
// was nicht an einem einzelnen Antrag hängt, etwa die Liste aller Anträge.
func (h *Handler) NurSchulleitung(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !domain.IstSchulleitung(Person(r).Rolle) {
			common.RespondError(w, http.StatusForbidden, "Das dürfen nur Mitarbeiter und Administratoren.")
			return
		}
		next.ServeHTTP(w, r)
	})
}
