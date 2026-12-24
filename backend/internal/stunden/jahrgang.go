package stunden

import (
	"regexp"
	"strconv"
	"strings"

	"schul-orga/backend/internal/domain"
)

type tafelSchluessel struct {
	jahrgang int
	zweig    string
	fach     string
}

// Klassennamen tragen Jahrgang und Zweig: „5g1“ ist Jahrgang 5 im Gymnasialzweig.
var klassenMuster = regexp.MustCompile(`^(\d+)([A-Z])`)

func normiert(s string) string {
	return strings.ToUpper(strings.TrimSpace(s))
}

func stundentafel(eintraege []domain.CurriculumHour) map[tafelSchluessel]int {
	out := make(map[tafelSchluessel]int, len(eintraege))
	for _, e := range eintraege {
		zweig, fach := normiert(e.Branch), normiert(e.SubjectID)
		if e.Grade > 0 && zweig != "" && fach != "" {
			out[tafelSchluessel{e.Grade, zweig, fach}] = e.HoursPerWeek
		}
	}
	return out
}

func jahrgangUndZweig(klasse string) (int, string) {
	teile := klassenMuster.FindStringSubmatch(normiert(klasse))
	if teile == nil {
		return 0, ""
	}
	jahrgang, _ := strconv.Atoi(teile[1])
	return jahrgang, teile[2]
}
