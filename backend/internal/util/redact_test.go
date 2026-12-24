package util

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Ein Schlüssel aus einem Freigabe- oder Status-Link. Wer ihn kennt, antwortet als Stelle
// oder sieht den Antrag; er darf deshalb in keinem Protokoll stehen.
const geheimerSchluessel = "hS8x3kQ_geheimerSchluesselOhneBindestrich"

var schluesselPfade = []struct{ pfad, geschwaerzt string }{
	{"/approval/" + geheimerSchluessel, "/approval/[REDACTED]"},
	{"/status/" + geheimerSchluessel, "/status/[REDACTED]"},
	{"/api/tasks/approve/" + geheimerSchluessel, "/api/tasks/approve/[REDACTED]"},
	{"/api/tasks/track/" + geheimerSchluessel, "/api/tasks/track/[REDACTED]"},
}

func TestRedactPath(t *testing.T) {
	for _, f := range schluesselPfade {
		if got := RedactPath(f.pfad); got != f.geschwaerzt {
			t.Errorf("RedactPath(%q) = %q, erwartet %q", f.pfad, got, f.geschwaerzt)
		}
	}
	for _, p := range []string{"/", "/api/tasks", "/api/tasks/approve", "/approval", "/approval/", "/status", "/statusseite/x", "/dashboard/antraege"} {
		if got := RedactPath(p); got != p {
			t.Errorf("RedactPath(%q) = %q, erwartet unverändert", p, got)
		}
	}
}

func TestSlogRequestLoggerSchwaerztSchluessel(t *testing.T) {
	vorher := slog.Default()
	defer slog.SetDefault(vorher)
	var buf bytes.Buffer
	slog.SetDefault(slog.New(slog.NewJSONHandler(&buf, nil)))

	h := SlogRequestLogger(false)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	for _, f := range schluesselPfade {
		for _, methode := range []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete} {
			buf.Reset()
			h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(methode, f.pfad, nil))
			pruefeGeschwaerzt(t, "SlogRequestLogger "+methode, buf.String(), f.geschwaerzt)
		}
	}
}

func pruefeGeschwaerzt(t *testing.T, wer, protokoll, geschwaerzt string) {
	t.Helper()
	if strings.Contains(protokoll, geheimerSchluessel) {
		t.Errorf("%s protokolliert den Schlüssel: %s", wer, protokoll)
	}
	if !strings.Contains(protokoll, `"path":"`+geschwaerzt+`"`) {
		t.Errorf("%s: erwartet Pfad %q im Protokoll, bekam %s", wer, geschwaerzt, protokoll)
	}
}
