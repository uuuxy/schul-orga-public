// planung_export_wuensche.go – Alles, was die Lehrkräfte für ein Schuljahr abgegeben haben, als
// Tabelle für die Schulleitung: eine Zeile je Person, die Wünsche nach ihren drei Stufen.
package api

import (
	"context"
	"encoding/csv"
	"fmt"
	"log/slog"
	"mime"
	"net/http"
	"strings"
	"time"

	"schul-orga/backend/internal/api/common"
	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/stunden"
)

var einsatzwuenscheSpalten = []string{
	"Kürzel", "E-Mail", "Abgegeben am", "Deputat", "Reduzierung", "Grund", "Soll",
	"Sehr gern", "Gern", "Wenn nötig",
	"Klassenleitung", "AGs", "Aufsichten", "Stundenplan", "Hinweis",
}

// HandleExportEinsatzwuensche: GET /planung/einsatzwuensche?year=
func (h *Handler) HandleExportEinsatzwuensche(w http.ResponseWriter, r *http.Request) {
	jahr := schuljahrAus(r)
	zeilen, err := h.einsatzwuenscheZeilen(r.Context(), jahr)
	if err != nil {
		common.Gescheitert(w, err, "Die Einsatzwünsche konnten nicht geladen werden.")
		return
	}
	alsTabelle(w, "utf-8", "einsatzwuensche_"+jahr)
	_, _ = w.Write([]byte("\xef\xbb\xbf")) // BOM: Excel erkennt sonst die Umlaute nicht
	schreiber := csv.NewWriter(w)
	schreiber.Comma = ';'
	if err := schreiber.WriteAll(append([][]string{einsatzwuenscheSpalten}, zeilen...)); err != nil {
		slog.Error("Export der Einsatzwünsche abgebrochen", "error", err)
	}
}

// alsTabelle kündigt eine CSV-Datei zum Speichern an.
func alsTabelle(w http.ResponseWriter, zeichensatz, name string) {
	w.Header().Set("Content-Type", "text/csv; charset="+zeichensatz)
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": strings.ReplaceAll(name, "/", "-") + ".csv"}))
}

func (h *Handler) einsatzwuenscheZeilen(ctx context.Context, jahr string) ([][]string, error) {
	lehrkraefte, err := h.store.GetPlanungslehrkraefte(ctx, jahr)
	if err != nil {
		return nil, err
	}
	matrix, err := h.store.GetMatrixData(ctx, jahr)
	if err != nil {
		return nil, err
	}
	wuensche, err := h.store.GetWishes(ctx, jahr)
	if err != nil {
		return nil, err
	}
	stufen := wuenscheJeStufe(wuensche, matrix)
	zeilen := make([][]string, 0, len(lehrkraefte))
	for _, l := range lehrkraefte {
		reduzierung := &l.Reduzierung
		if l.Deputat == nil {
			reduzierung = nil // keine Angabe, keine Null
		}
		zeile := []string{
			l.Kuerzel, l.Email, zeitpunkt(l.AbgegebenAm), stundenzahl(l.Deputat), stundenzahl(reduzierung), l.Grund, stundenzahl(stunden.Soll(l.LehrkraftStunden)),
			strings.Join(stufen[l.Kuerzel][0], ", "), strings.Join(stufen[l.Kuerzel][1], ", "), strings.Join(stufen[l.Kuerzel][2], ", "),
			l.Klassenleitung, l.AGs, l.Aufsichten, l.Stundenplan, l.Hinweis,
		}
		for i := range zeile {
			zeile[i] = ohneFormel(zeile[i])
		}
		zeilen = append(zeilen, zeile)
	}
	return zeilen, nil
}

// wuenscheJeStufe: je Kürzel die Wünsche der drei Stufen als „5g1 Deutsch“, in der Reihenfolge der Klassen.
func wuenscheJeStufe(wuensche []domain.Wish, matrix *domain.MatrixData) map[string][3][]string {
	fachName := make(map[string]string, len(matrix.Subjects))
	for _, s := range matrix.Subjects {
		fachName[s.ID] = s.Name
	}
	jeStufe := map[string][3][]string{}
	for _, k := range matrix.Classes {
		for _, wunsch := range wuensche {
			if wunsch.ClassID != k.ID || wunsch.Priority < 1 || wunsch.Priority > 3 {
				continue
			}
			stufen := jeStufe[wunsch.UserKuerzel]
			stufen[wunsch.Priority-1] = append(stufen[wunsch.Priority-1], k.Name+" "+fachName[wunsch.SubjectID])
			jeStufe[wunsch.UserKuerzel] = stufen
		}
	}
	return jeStufe
}

func zeitpunkt(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Local().Format("02.01.2006 15:04")
}

// stundenzahl mit Komma, wie Excel sie auf Deutsch erwartet; ohne Angabe leer.
func stundenzahl(f *float64) string {
	if f == nil {
		return ""
	}
	return strings.ReplaceAll(fmt.Sprintf("%g", *f), ".", ",")
}

// ohneFormel: Ein Text, der mit = + - @ beginnt, wäre in Excel eine Formel. Ein Hochkomma davor
// macht ihn zu Text (die Angaben stammen von Lehrkräften).
func ohneFormel(text string) string {
	if text != "" && strings.ContainsRune("=+-@\t\r", rune(text[0])) {
		return "'" + text
	}
	return text
}
