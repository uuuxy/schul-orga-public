package kollegium

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"

	"schul-orga/backend/internal/api/common"
	"schul-orga/backend/internal/domain"

	"github.com/xuri/excelize/v2"
)

const hoechstensBytes = 5 << 20

// leseDatei liest die Lehrkräfte aus der hochgeladenen Datei (Feld „file“) und zählt, was darin
// keine ist. Geht das nicht, antwortet es mit 400 und dem Grund.
func leseDatei(w http.ResponseWriter, r *http.Request) (liste []domain.Lehrkraft, ausgelassen int, ok bool) {
	r.Body = http.MaxBytesReader(w, r.Body, hoechstensBytes)
	datei, kopf, err := r.FormFile("file")
	if err != nil {
		common.RespondError(w, http.StatusBadRequest, "Die Datei fehlt oder ist größer als 5 MB.")
		return nil, 0, false
	}
	defer datei.Close()
	inhalt, err := io.ReadAll(datei)
	if err == nil {
		liste, err = ausDatei(kopf.Filename, inhalt)
	}
	if err == nil {
		liste, ausgelassen, err = pruefe(liste)
	}
	if err != nil {
		common.RespondError(w, http.StatusBadRequest, err.Error())
		return nil, 0, false
	}
	return liste, ausgelassen, true
}

func ausDatei(name string, inhalt []byte) ([]domain.Lehrkraft, error) {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".vcf", ".vcard":
		return ausVCard(string(inhalt)), nil
	case ".xlsx":
		mappe, err := excelize.OpenReader(bytes.NewReader(inhalt))
		if err != nil {
			return nil, errors.New("Die Excel-Datei ließ sich nicht öffnen.")
		}
		defer mappe.Close()
		zeilen, err := mappe.GetRows(mappe.GetSheetName(mappe.GetActiveSheetIndex()))
		if err != nil {
			return nil, errors.New("Das Tabellenblatt ließ sich nicht lesen.")
		}
		return ausTabelle(zeilen)
	default:
		return ausTabelle(ausCSV(inhalt))
	}
}

// ausCSV liest mit Komma oder Semikolon, je nachdem, was die Kopfzeile in Spalten teilt.
func ausCSV(inhalt []byte) [][]string {
	for _, trenner := range []rune{';', ','} {
		leser := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(inhalt, []byte("\xef\xbb\xbf"))))
		leser.Comma, leser.FieldsPerRecord, leser.LazyQuotes = trenner, -1, true
		if zeilen, err := leser.ReadAll(); err == nil && len(zeilen) > 0 && len(zeilen[0]) > 1 {
			return zeilen
		}
	}
	return nil
}

// ausTabelle findet die Spalten nach ihrer Überschrift. Vorname und Nachname dürfen fehlen.
func ausTabelle(zeilen [][]string) ([]domain.Lehrkraft, error) {
	if len(zeilen) == 0 {
		return nil, errors.New("Die Datei enthält keine Tabelle.")
	}
	spalte := map[string]int{}
	for i, titel := range zeilen[0] {
		switch titel = strings.ToLower(strings.TrimSpace(titel)); {
		case strings.Contains(titel, "kürzel"), strings.Contains(titel, "kuerzel"):
			spalte["kuerzel"] = i + 1
		case strings.Contains(titel, "vorname"):
			spalte["vorname"] = i + 1
		case strings.Contains(titel, "nachname"):
			spalte["nachname"] = i + 1
		case strings.Contains(titel, "mail"):
			spalte["email"] = i + 1
		}
	}
	if spalte["kuerzel"] == 0 || spalte["email"] == 0 {
		return nil, errors.New("In der ersten Zeile fehlt die Spalte „Kürzel“ oder „E-Mail“.")
	}
	liste := make([]domain.Lehrkraft, 0, len(zeilen)-1)
	for _, zeile := range zeilen[1:] {
		feld := func(name string) string {
			if i := spalte[name]; i > 0 && i <= len(zeile) {
				return strings.TrimSpace(zeile[i-1])
			}
			return ""
		}
		liste = append(liste, domain.Lehrkraft{Email: feld("email"), Kuerzel: feld("kuerzel"), Vorname: feld("vorname"), Nachname: feld("nachname")})
	}
	return liste, nil
}

// ausVCard liest den Export des Adressbuchs in Roundcube (vCard 3.0). Das Kürzel steht dort als
// Namenszusatz: N:Nachname;Vorname;;;Kürzel.
func ausVCard(inhalt string) []domain.Lehrkraft {
	liste := []domain.Lehrkraft{}
	for _, karte := range strings.Split(strings.ReplaceAll(inhalt, "\r\n", "\n"), "BEGIN:VCARD")[1:] {
		var l domain.Lehrkraft
		for _, zeile := range strings.Split(karte, "\n") {
			feld, wert, _ := strings.Cut(strings.TrimSpace(zeile), ":")
			switch feld, _, _ = strings.Cut(feld, ";"); feld {
			case "N":
				if name := strings.Split(wert, ";"); len(name) >= 5 {
					l.Nachname, l.Vorname, l.Kuerzel = strings.TrimSpace(name[0]), strings.TrimSpace(name[1]), strings.TrimSpace(name[4])
				}
			case "EMAIL":
				l.Email = strings.TrimSpace(wert)
			}
		}
		if !strings.Contains(strings.ToLower(l.Email), "newsletter") {
			liste = append(liste, l)
		}
	}
	return liste
}

// pruefe lässt aus, was ohne Adresse oder Kürzel dasteht, und lehnt ab, was nicht eindeutig ist.
func pruefe(zeilen []domain.Lehrkraft) (liste []domain.Lehrkraft, ausgelassen int, err error) {
	jeAdresse, jeKuerzel := map[string]domain.Lehrkraft{}, map[string]domain.Lehrkraft{}
	for _, zeile := range zeilen {
		if zeile.Email == "" || zeile.Kuerzel == "" {
			ausgelassen++
			continue
		}
		l, err := zeile.Bereinigt()
		if err != nil {
			return nil, 0, fmt.Errorf("%s (%s): %w", zeile.Kuerzel, zeile.Email, err)
		}
		if vorher, doppelt := jeAdresse[l.Email]; doppelt {
			if vorher.Kuerzel != l.Kuerzel {
				return nil, 0, fmt.Errorf("%s steht mit zwei Kürzeln in der Datei: %s und %s.", l.Email, vorher.Kuerzel, l.Kuerzel)
			}
			continue
		}
		if vorher, doppelt := jeKuerzel[l.Kuerzel]; doppelt {
			return nil, 0, fmt.Errorf("Das Kürzel %s steht zweimal in der Datei: %s und %s.", l.Kuerzel, vorher.Email, l.Email)
		}
		jeAdresse[l.Email], jeKuerzel[l.Kuerzel] = l, l
		liste = append(liste, l)
	}
	if len(liste) == 0 {
		return nil, 0, errors.New("In der Datei steht keine Lehrkraft mit Adresse und Kürzel.")
	}
	return liste, ausgelassen, nil
}
