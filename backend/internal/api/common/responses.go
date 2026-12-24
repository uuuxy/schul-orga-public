// Datei: responses.go – JSON-Antworten und Fehlerausgaben.
package common

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"schul-orga/backend/internal/domain"
)

// RespondJSON schreibt payload als JSON mit dem angegebenen HTTP-Statuscode.
// Fehler beim Encodieren werden geloggt, aber nicht an den Client zurückgegeben.
func RespondJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		slog.Error("Failed to encode JSON response", "error", err)
	}
}

// RespondError schreibt eine JSON-Fehlerantwort der Form {"error": msg}.
func RespondError(w http.ResponseWriter, status int, msg string) {
	RespondJSON(w, status, map[string]string{"error": msg})
}

// RespondSaveError antwortet auf einen Fehler beim Speichern: 409 mit duplicateMsg, wenn ein
// eindeutiger Wert schon vergeben ist (domain.ErrDuplicate), sonst 500 mit failMsg. Die Ursache
// eines 500 kommt ins Log, weil die Antwort sie bewusst nicht nennt.
func RespondSaveError(w http.ResponseWriter, err error, duplicateMsg, failMsg string) {
	if errors.Is(err, domain.ErrDuplicate) {
		RespondError(w, http.StatusConflict, duplicateMsg)
		return
	}
	slog.Error(failMsg, "error", err)
	RespondError(w, http.StatusInternalServerError, failMsg)
}
