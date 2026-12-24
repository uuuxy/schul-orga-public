package main

import (
	"errors"
	"os"
)

// beschreibbar prüft beim Start, ob sich im Ordner der Anhänge Dateien ablegen lassen. Sonst merkte
// es erst die erste Lehrkraft, die etwas anhängt.
func beschreibbar(ordner string) error {
	if err := os.MkdirAll(ordner, 0o750); err != nil {
		return err
	}
	probe, err := os.CreateTemp(ordner, ".probe-*")
	if err != nil {
		return err
	}
	return errors.Join(probe.Close(), os.Remove(probe.Name()))
}
