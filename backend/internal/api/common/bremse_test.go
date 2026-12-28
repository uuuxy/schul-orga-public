package common

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"schul-orga/backend/internal/config"
)

func TestZuViele(t *testing.T) {
	grenze := config.RateLimitConfig{MaxRequests: 2, Window: time.Hour}
	for i, erwartet := range []bool{false, false, true, true} {
		w := httptest.NewRecorder()
		if got := ZuViele(w, "test", "anna", grenze); got != erwartet {
			t.Fatalf("Anfrage %d: gebremst %v, erwartet %v", i+1, got, erwartet)
		}
		if erwartet && (w.Code != 429 || w.Header().Get("Retry-After") == "" || !strings.Contains(w.Body.String(), "60 Minuten")) {
			t.Errorf("Antwort: %d, %q, %s", w.Code, w.Header().Get("Retry-After"), w.Body)
		}
	}
	if ZuViele(httptest.NewRecorder(), "test", "bernd", grenze) {
		t.Error("Bernd wird für Anna gebremst")
	}
}

// Nachfragen zählt nicht mit. Gebremst wird, wer so oft gescheitert ist, wie er darf.
func TestNurWasScheitertZaehlt(t *testing.T) {
	grenze := config.RateLimitConfig{MaxRequests: 2, Window: time.Hour}
	for gescheitert, erwartet := range []bool{false, false, true} {
		for range 3 {
			w := httptest.NewRecorder()
			if got := SchonZuViele(w, "scheitern", "anna", grenze); got != erwartet || (w.Code == 429) != erwartet {
				t.Fatalf("nach %d Fehlern: gebremst %v (%d), erwartet %v", gescheitert, got, w.Code, erwartet)
			}
		}
		Mitzaehlen("scheitern", "anna", grenze)
	}
}

func TestNachDemZeitraumBeginntDieZaehlungNeu(t *testing.T) {
	grenze := config.RateLimitConfig{MaxRequests: 1, Window: time.Minute}
	beginn := time.Now()
	zaehle("neu", grenze, 1, beginn)
	if warten := zaehle("neu", grenze, 1, beginn.Add(20*time.Second)); warten != 40*time.Second {
		t.Errorf("noch zu warten: %v, erwartet 40s", warten)
	}
	if warten := zaehle("neu", grenze, 1, beginn.Add(time.Minute)); warten != 0 {
		t.Errorf("nach einer Minute noch gebremst: %v", warten)
	}
	zaehle("andere", grenze, 1, beginn.Add(3*time.Hour))
	if _, da := gezaehlt["neu"]; da {
		t.Error("Abgelaufenes bleibt im Speicher")
	}
}

func TestWartezeit(t *testing.T) {
	for sekunden, erwartet := range map[int]string{0: "einen Moment", 45: "45 Sekunden", 121: "3 Minuten", 3600: "60 Minuten"} {
		if got := wartezeit(sekunden); got != erwartet {
			t.Errorf("wartezeit(%d) = %q, erwartet %q", sekunden, got, erwartet)
		}
	}
}
