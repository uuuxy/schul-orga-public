package common

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRespondJSON(t *testing.T) {
	w := httptest.NewRecorder()
	payload := map[string]string{"key": "value"}

	RespondJSON(w, http.StatusOK, payload)

	if status := w.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	if contentType := w.Header().Get("Content-Type"); contentType != "application/json" {
		t.Errorf("handler returned wrong content type: got %v want %v", contentType, "application/json")
	}

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	if err != nil {
		t.Fatalf("failed to parse response JSON: %v", err)
	}

	if response["key"] != "value" {
		t.Errorf("handler returned wrong body: got %v want %v", response["key"], "value")
	}
}

func TestRespondError(t *testing.T) {
	w := httptest.NewRecorder()
	msg := "internal server error"

	RespondError(w, http.StatusInternalServerError, msg)

	if status := w.Code; status != http.StatusInternalServerError {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusInternalServerError)
	}

	if contentType := w.Header().Get("Content-Type"); contentType != "application/json" {
		t.Errorf("handler returned wrong content type: got %v want %v", contentType, "application/json")
	}

	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	if err != nil {
		t.Fatalf("failed to parse response JSON: %v", err)
	}

	if response["error"] != msg {
		t.Errorf("handler returned wrong error message: got %v want %v", response["error"], msg)
	}
}

func TestRespondJSON_EncodeError(t *testing.T) {
	w := httptest.NewRecorder()
	// Eine Funktion lässt sich nicht als JSON schreiben: So scheitert die Antwort.
	payload := map[string]interface{}{
		"func": func() {},
	}

	RespondJSON(w, http.StatusOK, payload)

	if status := w.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	if contentType := w.Header().Get("Content-Type"); contentType != "application/json" {
		t.Errorf("handler returned wrong content type: got %v want %v", contentType, "application/json")
	}

	// Der Körper bleibt leer, Status und Kopfzeilen sind schon hinaus.
}
