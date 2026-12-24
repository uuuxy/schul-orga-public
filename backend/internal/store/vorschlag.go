// vorschlag.go – Den automatischen Vorschlag speichern. Gerechnet wird er in stunden.Vorschlagen.
package store

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/lib/pq"

	"schul-orga/backend/internal/domain"
)

// VorschlagUebernehmen ersetzt die Zuteilungen aus dem letzten Vorschlag durch die neuen. Was von
// Hand zugeteilt ist, bleibt, auch wenn es erst nach dem Rechnen dazukam.
func (s *Store) VorschlagUebernehmen(ctx context.Context, schoolYear string, zuteilungen []domain.Zuteilung) error {
	klassen, faecher, lehrkraefte := make([]int64, len(zuteilungen)), make([]string, len(zuteilungen)), make([]int64, len(zuteilungen))
	for i, z := range zuteilungen {
		klassen[i], faecher[i], lehrkraefte[i] = int64(z.ClassID), z.SubjectID, int64(z.UserID)
	}
	return s.inTransaktion(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx,
			`DELETE FROM zuteilungen WHERE school_year = $1 AND herkunft = 'vorschlag'`, schoolYear); err != nil {
			return fmt.Errorf("VorschlagUebernehmen: alten Vorschlag entfernen: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO zuteilungen (school_year, class_id, subject_id, user_id, herkunft)
			SELECT $1::text, v.class_id, v.subject_id, v.user_id, 'vorschlag'
			FROM unnest($2::int[], $3::text[], $4::int[]) AS v(class_id, subject_id, user_id)
			WHERE NOT EXISTS (SELECT 1 FROM zuteilungen z JOIN users u ON u.id = z.user_id AND u.deleted_at IS NULL
			                  WHERE z.school_year = $1::text AND z.class_id = v.class_id AND z.subject_id = v.subject_id)
			ON CONFLICT DO NOTHING`,
			schoolYear, pq.Array(klassen), pq.Array(faecher), pq.Array(lehrkraefte)); err != nil {
			return fmt.Errorf("VorschlagUebernehmen: zuteilen: %w", err)
		}
		return nil
	})
}
