// task_validation_details.go – Die Angaben, die nur eine Antragsart abfragt (Feld details, JSON).
// Was darin steht, kennt das Formular; der Server prüft, was rechnen muss: Kosten und Uhrzeiten.
package tasks

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"schul-orga/backend/internal/domain"
)

// detailsPruefen prüft die Angaben und ersetzt sie durch die bereinigten.
func detailsPruefen(t *domain.Task) error {
	if t.Details == "" {
		return nil
	}
	var angaben map[string]any
	if err := json.Unmarshal([]byte(t.Details), &angaben); err != nil {
		return errors.New("Die Angaben lassen sich nicht lesen.")
	}
	alsText(angaben)
	if err := kostenPruefen(angaben); err != nil {
		return err
	}
	if err := uhrzeitenPruefen(angaben); err != nil {
		return err
	}
	bereinigt, err := json.Marshal(angaben)
	if err != nil {
		return fmt.Errorf("Die Angaben lassen sich nicht speichern: %w", err)
	}
	t.Details = string(bereinigt)
	return nil
}

// alsText macht aus jedem Text in den Angaben reinen Text, auch in verschachtelten.
func alsText(wert any) any {
	switch w := wert.(type) {
	case string:
		return nurText(w)
	case map[string]any:
		for k, v := range w {
			w[k] = alsText(v)
		}
	case []any:
		for i, v := range w {
			w[i] = alsText(v)
		}
	}
	return wert
}

// kostenPruefen: Kosten sind freiwillig; wenn, dann eine Zahl ab 0, mit Komma oder Punkt.
func kostenPruefen(angaben map[string]any) error {
	betrag, _ := angaben["cost"].(string)
	if betrag == "" {
		return nil
	}
	n, err := strconv.ParseFloat(strings.ReplaceAll(betrag, ",", "."), 64)
	switch {
	case err != nil:
		return errors.New("Die Kosten müssen eine Zahl sein.")
	case n < 0:
		return errors.New("Die Kosten dürfen nicht negativ sein.")
	}
	return nil
}

// uhrzeitenPruefen: Beginn und Ende gehören zusammen und sind Uhrzeiten; das Ende darf auf dem
// nächsten Tag liegen (Lesenacht). Der Ausflug nennt sie anders als die Veranstaltung.
func uhrzeitenPruefen(angaben map[string]any) error {
	von, bis := uhrzeit(angaben, "start_time", "time_start"), uhrzeit(angaben, "end_time", "time_end")
	if von == "" && bis == "" {
		return nil
	}
	if von == "" || bis == "" {
		return errors.New("Bitte beide Uhrzeiten angeben, von und bis.")
	}
	for _, u := range []string{von, bis} {
		if _, err := time.Parse("15:04", u); err != nil {
			return errors.New("Eine Uhrzeit ist ungültig.")
		}
	}
	return nil
}

func uhrzeit(angaben map[string]any, namen ...string) string {
	for _, name := range namen {
		if u, _ := angaben[name].(string); u != "" {
			return u
		}
	}
	return ""
}
