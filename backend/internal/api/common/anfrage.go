package common

import (
	"encoding/json"
	"log/slog"
	"net/http"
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

// Gescheitert antwortet mit 500 und einem Satz, der sagt, was nicht ging. Die Ursache steht im Log.
func Gescheitert(w http.ResponseWriter, err error, satz string) {
	slog.Error(satz, "error", err)
	RespondError(w, http.StatusInternalServerError, satz)
}

// Erledigt antwortet, wenn es außer dem Erfolg nichts zu sagen gibt.
func Erledigt(w http.ResponseWriter) {
	RespondJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
