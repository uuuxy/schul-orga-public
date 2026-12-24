// planung_export_untis.go – die Unterrichtsverteilung als CSV für den Import in Untis.
package api

import (
	"encoding/csv"
	"log/slog"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/charmap"

	"schul-orga/backend/internal/api/common"
	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/stunden"
)

// HandleExportUntis: GET /planung/untis?year= – Untis liest Windows-1252 mit Strichpunkt.
func (h *Handler) HandleExportUntis(w http.ResponseWriter, r *http.Request) {
	jahr := schuljahrAus(r)
	matrix, err := h.store.GetMatrixData(r.Context(), jahr)
	if err != nil {
		common.Gescheitert(w, err, "Die Klassen und Fächer konnten nicht geladen werden.")
		return
	}
	zuteilungen, err := h.store.GetZuteilungen(r.Context(), jahr)
	if err != nil {
		common.Gescheitert(w, err, "Die Zuteilungen konnten nicht geladen werden.")
		return
	}
	alsTabelle(w, "windows-1252", "untis_"+jahr+"_"+time.Now().Format("20060102_1504"))
	datei := csv.NewWriter(encoding.ReplaceUnsupported(charmap.Windows1252.NewEncoder()).Writer(w))
	datei.Comma = ';'
	if err := datei.WriteAll(untisZeilen(matrix, zuteilungen)); err != nil {
		slog.Error("Untis-Export abgebrochen", "error", err)
	}
}

// untisZeilen: je Klasse und Fach mit Stunden eine Zeile. Teilen sich mehrere Lehrkräfte die Zelle,
// stehen sie zusammen darin; ist sie offen, bleibt die Spalte leer.
func untisZeilen(matrix *domain.MatrixData, zuteilungen []domain.Zuteilung) [][]string {
	lehrkraefte := map[stunden.Zelle][]string{}
	for _, z := range zuteilungen {
		zelle := stunden.Zelle{ClassID: z.ClassID, SubjectID: z.SubjectID}
		lehrkraefte[zelle] = append(lehrkraefte[zelle], z.UserKuerzel)
	}
	tafel := stunden.NeueTafel(matrix)
	zeilen := [][]string{{"Klasse", "Fach", "Lehrer", "Stunden"}}
	for _, klasse := range matrix.Classes {
		for _, fach := range matrix.Subjects {
			anzahl := tafel.Stunden(klasse.ID, fach.ID)
			if anzahl <= 0 {
				continue
			}
			kuerzel := lehrkraefte[stunden.Zelle{ClassID: klasse.ID, SubjectID: fach.ID}]
			slices.Sort(kuerzel)
			zeilen = append(zeilen, []string{klasse.Name, fach.ID, strings.Join(kuerzel, ", "), strconv.Itoa(anzahl)})
		}
	}
	return zeilen
}
