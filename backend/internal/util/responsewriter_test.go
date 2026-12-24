package util

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// Das Protokoll verpackt den ResponseWriter.
// Trotzdem muss die Live-Verbindung jedes Ereignis sofort verschicken können.
func TestProtokollLaesstFlushDurch(t *testing.T) {
	var fehler error
	kette := SlogRequestLogger(false)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fehler = http.NewResponseController(w).Flush()
	}))
	innen := httptest.NewRecorder()
	kette.ServeHTTP(innen, httptest.NewRequest(http.MethodGet, "/api/events", nil))
	if fehler != nil || !innen.Flushed {
		t.Fatalf("Flush kommt nicht an: %v", fehler)
	}
}
