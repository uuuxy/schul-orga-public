// seed_stundentafel.go – die Stundentafel der Klassen, mit der eine neue Datenbank beginnt. Die
// Oberstufe hat Kurse, und jeder bringt seine Stunden mit (domain/oberstufe.go).
package store

import (
	"context"
	"fmt"

	"github.com/lib/pq"
)

// stundentafelVorgabe: Zweig → Jahrgang → Kennung des Fachs → Wochenstunden.
var stundentafelVorgabe = map[string]map[int]map[string]int{
	"F": {
		5: {"D": 5, "M": 5, "E": 4, "G": 2, "GEO": 2, "BIO": 2, "KU": 2, "MU": 2, "SPO": 3, "REV": 2, "RKA": 2, "ETHI": 2, "KL": 1},
		6: {"D": 5, "M": 5, "E": 4, "G": 2, "GEO": 2, "BIO": 2, "KU": 2, "MU": 2, "SPO": 3, "REV": 2, "RKA": 2, "ETHI": 2, "KL": 1},
	},
	"G": {
		5:  {"D": 4, "M": 4, "E": 4, "BIO": 2, "G": 2, "GEO": 2, "KU": 2, "MU": 2, "SPO": 3, "REV": 2, "RKA": 2, "ETHI": 2, "INFO": 1, "KL": 1},
		6:  {"D": 4, "M": 4, "E": 4, "F": 3, "BIO": 2, "G": 2, "GEO": 2, "KU": 2, "MU": 2, "SPO": 3, "REV": 2, "RKA": 2, "ETHI": 2, "INFO": 1, "KL": 1},
		7:  {"D": 4, "M": 4, "E": 3, "F": 3, "BIO": 2, "CH": 2, "PH": 2, "G": 2, "GEO": 2, "POWI": 2, "KU": 2, "MU": 2, "SPO": 3, "REV": 2, "RKA": 2, "ETHI": 2, "INFO": 2, "KL": 1},
		8:  {"D": 4, "M": 4, "E": 3, "F": 3, "BIO": 2, "CH": 2, "PH": 2, "G": 2, "GEO": 2, "POWI": 2, "KU": 2, "MU": 2, "SPO": 3, "REV": 2, "RKA": 2, "ETHI": 2, "INFO": 2, "KL": 1},
		9:  {"D": 4, "M": 4, "E": 3, "F": 3, "BIO": 2, "CH": 2, "PH": 2, "G": 2, "GEO": 2, "POWI": 2, "KU": 2, "MU": 2, "SPO": 3, "REV": 2, "RKA": 2, "ETHI": 2, "INFO": 2, "WPU": 2, "KL": 1},
		10: {"D": 4, "M": 4, "E": 3, "F": 3, "BIO": 2, "CH": 2, "PH": 2, "G": 2, "GEO": 2, "POWI": 2, "SPO": 2, "REV": 2, "RKA": 2, "ETHI": 2, "INFO": 2, "WPU": 2, "KL": 1},
	},
	"R": {
		5:  {"D": 5, "M": 5, "E": 4, "BIO": 2, "G": 2, "GEO": 2, "KU": 2, "MU": 2, "SPO": 3, "REV": 2, "RKA": 2, "ETHI": 2, "KL": 1},
		6:  {"D": 5, "M": 5, "E": 4, "BIO": 2, "G": 2, "GEO": 2, "KU": 2, "MU": 2, "SPO": 3, "REV": 2, "RKA": 2, "ETHI": 2, "KL": 1},
		7:  {"D": 4, "M": 4, "E": 4, "BIO": 2, "CH": 2, "PH": 2, "G": 2, "GEO": 2, "POWI": 2, "KU": 2, "MU": 1, "SPO": 3, "REV": 2, "RKA": 2, "ETHI": 2, "INFO": 1, "WPU": 2, "KL": 1},
		8:  {"D": 4, "M": 4, "E": 4, "BIO": 2, "CH": 2, "PH": 2, "G": 2, "GEO": 2, "POWI": 2, "KU": 2, "MU": 1, "SPO": 3, "REV": 2, "RKA": 2, "ETHI": 2, "INFO": 1, "WPU": 2, "KL": 1},
		9:  {"D": 4, "M": 4, "E": 3, "BIO": 2, "CH": 2, "PH": 2, "G": 2, "GEO": 2, "POWI": 2, "KU": 1, "MU": 1, "SPO": 3, "REV": 2, "RKA": 2, "ETHI": 2, "INFO": 1, "WPU": 2, "KL": 1},
		10: {"D": 4, "M": 4, "E": 3, "BIO": 2, "CH": 2, "PH": 2, "G": 2, "GEO": 2, "POWI": 2, "SPO": 2, "REV": 2, "RKA": 2, "ETHI": 2, "WPU": 2, "KL": 1},
	},
	"H": {
		5: {"D": 5, "M": 5, "E": 3, "BIO": 2, "G": 2, "GEO": 2, "AL": 2, "KU": 2, "MU": 1, "SPO": 3, "REV": 2, "RKA": 2, "ETHI": 2, "KL": 1},
		6: {"D": 5, "M": 5, "E": 3, "BIO": 2, "G": 2, "GEO": 2, "AL": 2, "KU": 2, "MU": 1, "SPO": 3, "REV": 2, "RKA": 2, "ETHI": 2, "KL": 1},
		7: {"D": 5, "M": 5, "E": 3, "BIO": 2, "CH": 1, "PH": 1, "G": 2, "GEO": 2, "POWI": 2, "AL": 3, "KU": 1, "MU": 1, "SPO": 3, "REV": 2, "RKA": 2, "ETHI": 2, "WPU": 2, "KL": 1},
		8: {"D": 5, "M": 5, "E": 3, "BIO": 2, "CH": 1, "PH": 1, "G": 2, "GEO": 2, "POWI": 2, "AL": 3, "KU": 1, "MU": 1, "SPO": 3, "REV": 2, "RKA": 2, "ETHI": 2, "WPU": 2, "KL": 1},
		9: {"D": 5, "M": 5, "E": 3, "BIO": 2, "CH": 1, "PH": 1, "G": 2, "GEO": 2, "POWI": 2, "AL": 3, "SPO": 3, "REV": 2, "RKA": 2, "ETHI": 2, "WPU": 2, "KL": 1},
	},
}

// SeedStundentafel trägt die Vorgabe ein, solange die Stundentafel leer ist.
func (s *Store) SeedStundentafel(ctx context.Context) error {
	var zweige, faecher []string
	var jahrgaenge, stunden []int
	for zweig, stufen := range stundentafelVorgabe {
		for jahrgang, tafel := range stufen {
			for fach, anzahl := range tafel {
				zweige, jahrgaenge = append(zweige, zweig), append(jahrgaenge, jahrgang)
				faecher, stunden = append(faecher, fach), append(stunden, anzahl)
			}
		}
	}
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO curriculum_hours (branch, grade, subject_id, hours_per_week)
		SELECT * FROM UNNEST($1::text[], $2::int[], $3::text[], $4::int[])
		WHERE NOT EXISTS (SELECT 1 FROM curriculum_hours)`,
		pq.Array(zweige), pq.Array(jahrgaenge), pq.Array(faecher), pq.Array(stunden))
	if err != nil {
		return fmt.Errorf("SeedStundentafel: %w", err)
	}
	return nil
}
