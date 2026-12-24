package common

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/url"

	"github.com/go-chi/chi/v5"
)

// Lies liest die Anfrage als JSON. Passt sie nicht, antwortet es mit 400 und meldet false.
func Lies[T any](w http.ResponseWriter, r *http.Request) (T, bool) {
	var anfrage T
	defer r.Body.Close()
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, MaxRequestBodySize)).Decode(&anfrage); err != nil {
		RespondError(w, http.StatusBadRequest, "Die Anfrage ist unvollständig oder falsch aufgebaut.")
		return anfrage, false
	}
	return anfrage, true
}

// Pfadteil liefert einen Namen aus der Adresse. chi gibt ihn verschlüsselt weiter, sobald irgendwo in der
// Adresse ein Schrägstrich verschlüsselt ist („Presse %2F Öffentlichkeit“), sonst im Klartext.
func Pfadteil(r *http.Request, name string) string {
	teil := chi.URLParam(r, name)
	if r.URL.RawPath == "" {
		return teil
	}
	if klartext, err := url.PathUnescape(teil); err == nil {
		return klartext
	}
	return teil
}

// Gescheitert antwortet mit 500 und einem Satz, der sagt, was nicht ging. Die Ursache steht im Log.
func Gescheitert(w http.ResponseWriter, err error, satz string) {
	slog.Error(satz, "error", err)
	RespondError(w, http.StatusInternalServerError, satz)
}

// LinkGescheitert antwortet, wenn hinter einem Link aus einer Mail kein Antrag kommt: Er gilt nicht
// (mehr), oder die Datenbank antwortet nicht, dann hilft ein zweiter Versuch.
func LinkGescheitert(w http.ResponseWriter, err error) {
	if errors.Is(err, sql.ErrNoRows) {
		RespondError(w, http.StatusNotFound, "Dieser Link ist ungültig oder abgelaufen.")
		return
	}
	Gescheitert(w, err, "Der Antrag konnte nicht geladen werden. Bitte versuchen Sie es noch einmal.")
}

// Erledigt antwortet, wenn es außer dem Erfolg nichts zu sagen gibt.
func Erledigt(w http.ResponseWriter) {
	RespondJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
