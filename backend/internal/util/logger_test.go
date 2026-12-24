package util

import (
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
)

// In Produktion landet jede Zeile als JSON auch in der Datei, deren Ordner angelegt wird.
func TestInitLogger(t *testing.T) {
	vorher := slog.Default()
	t.Cleanup(func() { slog.SetDefault(vorher) })
	datei := filepath.Join(t.TempDir(), "neu", "server.log")
	InitLogger("production", datei)
	slog.Info("Probe", "an", "weber@schule.test")
	inhalt, err := os.ReadFile(datei)
	if err != nil {
		t.Fatal(err)
	}
	var zeile map[string]any
	if err := json.Unmarshal(inhalt, &zeile); err != nil || zeile["msg"] != "Probe" || zeile["an"] != "w***@schule.test" {
		t.Errorf("Protokoll: %s (%v)", inhalt, err)
	}
	InitLogger("development", "")
	if slog.Default().Handler() == vorher.Handler() {
		t.Error("die Entwicklung bekommt ein eigenes Protokoll")
	}
}
