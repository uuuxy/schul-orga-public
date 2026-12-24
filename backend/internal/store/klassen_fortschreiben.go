// klassen_fortschreiben.go – „Klassen fortschreiben“: das nächste Schuljahr aus diesem anlegen.
//
// Übernommen werden die Klassen und die Kurse der Oberstufe, eine Stufe höher, und auf Wunsch die
// Zuteilungen: Wer eine Klasse hat, behält sie. Wünsche gehen nicht mit, die gibt jede Lehrkraft
// für jedes Jahr selbst ab (Assistent, „Weiterführen“).
package store

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/lib/pq"

	"schul-orga/backend/internal/domain"
)

// SchreibeKlassenFort legt Klassen und Kurse nur an, wenn das neue Jahr davon noch keine hat;
// Zuteilungen kommen nur in Zellen, die dort noch frei sind. Ein zweiter Lauf verdoppelt also nichts.
func (s *Store) SchreibeKlassenFort(ctx context.Context, von, nach string, mitZuteilungen bool) (domain.Fortschreibung, error) {
	f := domain.Fortschreibung{SchoolYear: nach}
	err := s.inTransaktion(ctx, func(tx *sql.Tx) error {
		alte, err := klassenVon(ctx, tx, von)
		if err != nil {
			return err
		}
		neue, err := legeFolgejahrAn(ctx, tx, &f, alte)
		if err != nil || !mitZuteilungen {
			return err
		}
		f.Zuteilungen, f.Ausgelassen, err = uebernimmZuteilungen(ctx, tx, von, nach, alte, neue)
		return err
	})
	return f, err
}

// legeFolgejahrAn liefert die Klassen des neuen Jahres und zählt in f, was es angelegt hat.
func legeFolgejahrAn(ctx context.Context, tx *sql.Tx, f *domain.Fortschreibung, alte []domain.Class) ([]domain.Class, error) {
	neue, err := klassenVon(ctx, tx, f.SchoolYear)
	if err != nil {
		return nil, err
	}
	stufen, err := stufenMitStundentafel(ctx, tx)
	if err != nil {
		return nil, err
	}
	// Klassen und Kurse je für sich: Wer die Oberstufe schon eingetragen hat, bekommt die Klassen noch.
	hatSchon := map[bool]bool{}
	for _, k := range neue {
		hatSchon[k.SchoolType == domain.Oberstufe] = true
	}
	var folge []domain.Folgeklasse
	var anlegen []domain.Class
	for _, k := range domain.FolgejahrKlassen(alte, stufen) {
		if !hatSchon[k.SchoolType == domain.Oberstufe] {
			folge, anlegen = append(folge, k), append(anlegen, k.Class)
		}
	}
	if err := legeKlassenAn(ctx, tx, f.SchoolYear, anlegen); err != nil {
		return nil, err
	}
	if neue, err = klassenVon(ctx, tx, f.SchoolYear); err != nil {
		return nil, err
	}
	f.Kurse, err = uebernimmKurse(ctx, tx, folge, neue)
	f.Klassen = len(domain.OhneOberstufe(anlegen))
	return neue, err
}

// uebernimmKurse gibt jeder neuen Spalte der Oberstufe die Kurse der alten, der sie folgt.
func uebernimmKurse(ctx context.Context, tx *sql.Tx, folge []domain.Folgeklasse, neue []domain.Class) (int, error) {
	neueID := idNachName(neue)
	var alt, neu []int
	for _, k := range folge {
		alt, neu = append(alt, k.Aus), append(neu, neueID[strings.ToUpper(k.Name)])
	}
	res, err := tx.ExecContext(ctx, `
		INSERT INTO kurse (class_id, subject_id, stunden)
		SELECT f.neu_id, k.subject_id, k.stunden
		FROM kurse k JOIN UNNEST($1::int[], $2::int[]) AS f(alt_id, neu_id) ON f.alt_id = k.class_id`, pq.Array(alt), pq.Array(neu))
	if err != nil {
		return 0, fmt.Errorf("Kurse übernehmen: %w", err)
	}
	anzahl, _ := res.RowsAffected()
	return int(anzahl), nil
}

func idNachName(klassen []domain.Class) map[string]int {
	ids := make(map[string]int, len(klassen))
	for _, k := range klassen {
		ids[strings.ToUpper(k.Name)] = k.ID
	}
	return ids
}

// stufenMitStundentafel: Für welche Jahrgänge und Zweige es eine Stundentafel gibt.
func stufenMitStundentafel(ctx context.Context, tx *sql.Tx) (func(int, string) bool, error) {
	rows, err := tx.QueryContext(ctx, `SELECT DISTINCT grade, UPPER(branch) FROM curriculum_hours`)
	if err != nil {
		return nil, fmt.Errorf("Stundentafel: %w", err)
	}
	defer rows.Close()
	type stufe struct {
		jahrgang int
		zweig    string
	}
	stufen := map[stufe]bool{}
	for rows.Next() {
		var st stufe
		if err := rows.Scan(&st.jahrgang, &st.zweig); err != nil {
			return nil, fmt.Errorf("Stundentafel: %w", err)
		}
		stufen[st] = true
	}
	return func(jahrgang int, zweig string) bool { return stufen[stufe{jahrgang, zweig}] }, rows.Err()
}

// uebernimmZuteilungen legt jede Zuteilung in der Folgeklasse an, als Zuteilung von Hand: Ein
// neuer Vorschlag lässt sie stehen. Wer gelöscht ist, kommt nicht mit, und ein Fach, das es in der
// neuen Stufe nicht gibt, auch nicht.
func uebernimmZuteilungen(ctx context.Context, tx *sql.Tx, von, nach string, alte, neue []domain.Class) (uebernommen, ausgelassen int, err error) {
	neueID := idNachName(neue)
	var alt, folge []int
	for _, k := range alte {
		if id, gibtEs := neueID[strings.ToUpper(domain.NextClassName(k.Name))]; gibtEs {
			alt, folge = append(alt, k.ID), append(folge, id)
		}
	}
	res, err := tx.ExecContext(ctx, `
		INSERT INTO zuteilungen (school_year, class_id, subject_id, user_id, herkunft)
		SELECT $3, neu.id, z.subject_id, z.user_id, 'hand'
		FROM zuteilungen z
		JOIN UNNEST($4::int[], $5::int[]) AS f(alt_id, neu_id) ON f.alt_id = z.class_id
		JOIN classes neu ON neu.id = f.neu_id
		JOIN users u ON u.id = z.user_id AND u.deleted_at IS NULL
		JOIN subjects s ON s.id = z.subject_id
		WHERE z.school_year = $2
		  AND (s.is_special_role
		    OR EXISTS (SELECT 1 FROM kurse k WHERE k.class_id = neu.id AND k.subject_id = z.subject_id)
		    OR EXISTS (
		        SELECT 1 FROM `+gueltigeTafel+` t
		        WHERE t.grade = neu.grade_level AND t.subject_id = z.subject_id
		          AND UPPER(t.branch) = UPPER(SUBSTRING(neu.name FROM '[A-Za-z]'))))
		  AND NOT EXISTS (SELECT 1 FROM zuteilungen v WHERE v.class_id = neu.id AND v.subject_id = z.subject_id)
		ON CONFLICT DO NOTHING`, nach, von, nach, pq.Array(alt), pq.Array(folge)) // $1 ist das Jahr der Stundentafel
	if err != nil {
		return 0, 0, fmt.Errorf("Zuteilungen übernehmen: %w", err)
	}
	anzahl, _ := res.RowsAffected()
	var alle int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM zuteilungen WHERE school_year = $1`, von).Scan(&alle); err != nil {
		return 0, 0, fmt.Errorf("Zuteilungen zählen: %w", err)
	}
	return int(anzahl), alle - int(anzahl), nil
}
