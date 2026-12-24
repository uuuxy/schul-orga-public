// subject_aliases.go – Fach-Alias-Zuordnung.
//
// Bildet verschiedene Schreibweisen von Fächern auf kanonische IDs ab.
package api

import "strings"

var subjectAliasReplacer = strings.NewReplacer("Ä", "AE", "Ö", "OE", "Ü", "UE", "ß", "SS")

var subjectMapping = map[string]string{
	// Mathematik
	"M": "M", "MA": "M", "MATHEMATIK": "M",
	// Deutsch
	"D": "D", "DE": "D", "DEUTSCH": "D",
	// Englisch
	"E": "E", "EN": "E", "ENGLISCH": "E",
	// Sport
	"SPO": "SPO", "SP": "SPO", "SPORT": "SPO",
	// Naturwissenschaften
	"BIO": "BIO", "BI": "BIO", "BIOLOGIE": "BIO",
	"PH": "PH", "PHY": "PH", "PHYSIK": "PH",
	"CH": "CH", "CHEMIE": "CH",
	"LBNW": "LBNW", "LERNBEREICH NATURWISSENSCHAFTEN": "LBNW",
	// Gesellschaftswissenschaften
	"G": "G", "GE": "G", "GES": "G", "GESCHICHTE": "G",
	"GEO": "GEO", "EK": "GEO", "GEOGRAFIE": "GEO", "ERDKUNDE": "GEO",
	"POWI": "POWI", "PW": "POWI", "POLITIK UND WIRTSCHAFT": "POWI",
	"LBGL": "LBGL", "LERNBEREICH GESELLSCHAFTSLEHRE": "LBGL",
	// Kunst / Musik / Ästhetik
	"KU": "KU", "KUNST": "KU",
	"MU": "MU", "MUSIK": "MU",
	"DSP": "DSP", "DARSTELLENDES SPIEL": "DSP",
	"LBAB": "LBÄB", "LBAEB": "LBÄB", "LBAE": "LBÄB", "LERNBEREICH AESTHETISCHE BILDUNG": "LBÄB",
	// Fremdsprachen
	"F": "F", "FR": "F", "FRZ": "F", "FRANZOESISCH": "F",
	"L": "L", "LAT": "L", "LATEIN": "L",
	"SPA": "SPA", "SPANISCH": "SPA",
	// Religion / Ethik
	"REV": "REV", "EV": "REV", "ER": "REV", "EVANGELISCHE RELIGION": "REV",
	"RKA": "RKA", "RK": "RKA", "KR": "RKA", "KATH": "RKA", "KATHOLISCHE RELIGION": "RKA",
	"ETH": "ETHI", "ETHI": "ETHI", "ETHIK": "ETHI",
	// Arbeitslehre / Beruf
	"AL": "AL", "ARBEITSLEHRE": "AL",
	"BBU": "BBU", "BERUFLICHE BILDUNG": "BBU",
	"BVBO": "BVBO", "BERUFSVORBEREITUNG": "BVBO",
	"RBPP": "RBPP",
	// Informatik / Digital
	"INF": "INFO", "IF": "INFO", "INFO": "INFO", "INFORMATIK": "INFO",
	"DW": "DW", "DIGITALE WELT": "DW",
	// Sonstige
	"DAZ": "DAZ", "DEUTSCH ALS ZWEITSPRACHE": "DAZ",
	"WPU": "WPU", "WU": "WU", "WUK": "WU",
	// Sonderrollen
	"KL": "KL", "TUT": "TUT", "GTAB": "GTAB", "GT": "GTAB",
}

// GetSubjectFromAbbreviation liefert zu einer anderen Schreibweise das Fach, wie es in der Datenbank
// heißt; leer, wenn keine bekannt ist.
func GetSubjectFromAbbreviation(abbr string) string {
	return subjectMapping[subjectAliasReplacer.Replace(strings.ToUpper(strings.TrimSpace(abbr)))]
}
