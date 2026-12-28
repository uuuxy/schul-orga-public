// planung_faecher_import.go – „Fächer der Lehrkräfte importieren“: eine Excel-Tabelle mit Kürzel und
// Fächern, je Lehrkraft eine Zeile oder mehrere.
package api

import (
	"net/http"
	"sort"
	"strings"

	"github.com/xuri/excelize/v2"

	"schul-orga/backend/internal/api/common"
	"schul-orga/backend/internal/domain"
)

const hoechstensImportBytes = 10 << 20

type faecherImportAntwort struct {
	Lehrkraefte int `json:"lehrkraefte"`
	Zuordnungen int `json:"zuordnungen"`
	// Unbekannt: Fächer aus der Tabelle, die es in der Planung nicht gibt.
	Unbekannt []string `json:"unbekannt"`
	// Neu: Kürzel, die es im Kollegium noch nicht gab. Sie stehen dort jetzt ohne Adresse.
	Neu []string `json:"neu"`
}

// HandleImportFaecher: POST /planung/faecher/import – ersetzt die Fächer aller Lehrkräfte, die in der
// Tabelle stehen.
func (h *Handler) HandleImportFaecher(w http.ResponseWriter, r *http.Request) {
	zeilen, ok := leseTabelle(w, r)
	if !ok {
		return
	}
	faecher, err := h.store.GetAllSubjects(r.Context())
	if err != nil {
		common.Gescheitert(w, err, "Die Fächer konnten nicht geladen werden.")
		return
	}
	zuordnungen, unbekannt := fachzuordnungen(zeilen, faecher)
	if len(zuordnungen) == 0 {
		common.RespondError(w, http.StatusBadRequest, "In der Tabelle steht keine Lehrkraft mit einem bekannten Fach. Gebraucht werden die Spalten „Kürzel“ und „Fächer“.")
		return
	}
	neu, err := h.store.FaecherImportieren(r.Context(), zuordnungen)
	if err != nil {
		common.Gescheitert(w, err, "Die Fächer konnten nicht importiert werden. Es hat sich nichts geändert.")
		return
	}
	kuerzel := map[string]bool{}
	for _, z := range zuordnungen {
		kuerzel[z.Kuerzel] = true
	}
	common.RespondJSON(w, http.StatusOK, faecherImportAntwort{Lehrkraefte: len(kuerzel), Zuordnungen: len(zuordnungen), Unbekannt: unbekannt, Neu: neu})
}

func leseTabelle(w http.ResponseWriter, r *http.Request) ([][]string, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, hoechstensImportBytes)
	datei, _, err := r.FormFile("file")
	if err != nil {
		common.RespondError(w, http.StatusBadRequest, "Die Datei fehlt oder ist größer als 10 MB.")
		return nil, false
	}
	defer datei.Close()
	mappe, err := excelize.OpenReader(datei)
	if err != nil {
		common.RespondError(w, http.StatusBadRequest, "Bitte eine Excel-Datei (.xlsx) wählen.")
		return nil, false
	}
	defer mappe.Close()
	zeilen, err := mappe.GetRows(mappe.GetSheetName(mappe.GetActiveSheetIndex()))
	if err != nil {
		common.RespondError(w, http.StatusBadRequest, "Das Tabellenblatt ließ sich nicht lesen.")
		return nil, false
	}
	return zeilen, true
}

// fachzuordnungen liest je Zeile ein Kürzel und seine Fächer, getrennt durch Kommas. Die Überschrift
// darf in den ersten zehn Zeilen stehen; ohne eine gelten die ersten beiden Spalten.
func fachzuordnungen(zeilen [][]string, faecher []domain.Subject) (liste []domain.Fachzuordnung, unbekannt []string) {
	bekannt := make(map[string]string, len(faecher))
	for _, f := range faecher {
		bekannt[strings.ToUpper(f.ID)] = f.ID
	}
	fremd := map[string]bool{}
	ab, kuerzelSpalte, fachSpalte := kopfzeile(zeilen)
	for _, zeile := range zeilen[ab:] {
		if len(zeile) <= max(kuerzelSpalte, fachSpalte) {
			continue
		}
		kuerzel := strings.ToUpper(strings.TrimSpace(zeile[kuerzelSpalte]))
		for _, angabe := range strings.Split(zeile[fachSpalte], ",") {
			angabe = strings.ToUpper(strings.TrimSpace(angabe))
			if kuerzel == "" || angabe == "" {
				continue
			}
			if id := fachID(angabe, bekannt); id != "" {
				liste = append(liste, domain.Fachzuordnung{Kuerzel: kuerzel, FachID: id})
			} else {
				fremd[angabe] = true
			}
		}
	}
	unbekannt = make([]string, 0, len(fremd))
	for f := range fremd {
		unbekannt = append(unbekannt, f)
	}
	sort.Strings(unbekannt)
	return liste, unbekannt
}

// kopfzeile liefert die erste Zeile mit Daten und die Spalten für Kürzel und Fächer.
func kopfzeile(zeilen [][]string) (ab, kuerzel, fach int) {
	kuerzel, fach = 0, 1
	for i := 0; i < len(zeilen) && i < 10; i++ {
		gefunden := false
		for j, titel := range zeilen[i] {
			titel = strings.ToLower(titel)
			if strings.Contains(titel, "kürzel") || strings.Contains(titel, "kuerzel") {
				kuerzel, gefunden = j, true
			}
			if strings.Contains(titel, "fach") || strings.Contains(titel, "fächer") || strings.Contains(titel, "faecher") {
				fach, gefunden = j, true
			}
		}
		if gefunden {
			return i + 1, kuerzel, fach
		}
	}
	return 0, kuerzel, fach
}

// fachID kennt das Fach unter seiner Kennung oder einer üblichen Schreibweise (subject_aliases.go).
func fachID(angabe string, bekannt map[string]string) string {
	if id := bekannt[angabe]; id != "" {
		return id
	}
	return bekannt[strings.ToUpper(GetSubjectFromAbbreviation(angabe))]
}
