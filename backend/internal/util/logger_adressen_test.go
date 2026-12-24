package util

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"
)

func TestMaskiereAdressen(t *testing.T) {
	for text, soll := range map[string]string{
		"anna.weber@schule.test":                                  "a***@schule.test",
		"550 <jörg.müller@schule.test>: unbekannt, a@b.test auch": "550 <j***@schule.test>: unbekannt, a***@b.test auch",
		"ohne Adresse": "ohne Adresse",
		"@ allein":     "@ allein",
	} {
		if ist := MaskiereAdressen(text); ist != soll {
			t.Errorf("%q wird %q, erwartet %q", text, ist, soll)
		}
	}
}

// Ob als Text, Liste oder im Fehler des Mailservers: Ins Protokoll kommt keine ganze Adresse.
func TestProtokollOhneAdressen(t *testing.T) {
	var protokoll bytes.Buffer
	log := slog.New(slog.NewTextHandler(&protokoll, &slog.HandlerOptions{ReplaceAttr: ohneAdressen}))
	log.With("person", "weber@schule.test").Error("Mail an weber@schule.test", "an", []string{"weber@schule.test", "maier@schule.test"},
		"error", errors.New("550 weber@schule.test"), slog.Group("antrag", "von", "weber@schule.test"))
	if zeile := protokoll.String(); strings.Contains(zeile, "eber@") || strings.Count(zeile, "w***@schule.test") != 5 {
		t.Errorf("Protokoll: %s", zeile)
	}
}

// Wer die Seite wechselt, bevor sie geladen ist, bricht Anfragen ab. Das ist kein Fehler.
func TestProtokollOhneAbbrueche(t *testing.T) {
	var protokoll bytes.Buffer
	log := slog.New(ohneAbbrueche{slog.NewTextHandler(&protokoll, nil)})
	log.Error("abgebrochen", "error", fmt.Errorf("Anträge laden: %w", context.Canceled))
	log.Error("abgebrochen", "error", errors.New("pq: canceling statement due to user request"))
	log.Error("gescheitert", "error", errors.New("pq: connection refused"))
	log.Info("ohne Fehler", "status", 200)
	if zeilen := protokoll.String(); strings.Contains(zeilen, "abgebrochen") || strings.Count(zeilen, "\n") != 2 {
		t.Errorf("Protokoll:\n%s", zeilen)
	}
}
