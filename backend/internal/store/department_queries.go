// department_queries.go – Datenbankabfragen für Abteilungen.
//
// CRUD-Operationen für Schulabteilungen und Zweige.
package store

import (
	"fmt"

	"context"
	"database/sql"

	"schul-orga/backend/internal/domain"
)

// departmentFelder: die Spalten einer Abteilung, für departmentsAus (Tabelle als d).
const departmentFelder = "d.id, d.name, d.manager_email, COALESCE(d.description, ''), d.art, d.zur_kenntnis, d.vertretung_email"

// departmentsAus liest Abteilungen aus einer Abfrage mit departmentFelder.
func departmentsAus(rows *sql.Rows) ([]domain.Department, error) {
	defer rows.Close()
	depts := []domain.Department{}
	for rows.Next() {
		var d domain.Department
		if err := rows.Scan(&d.ID, &d.Name, &d.ManagerEmail, &d.Description, &d.Art, &d.ZurKenntnis, &d.Vertretung); err != nil {
			return nil, err
		}
		depts = append(depts, d)
	}
	return depts, rows.Err()
}

// GetDepartments gibt alle Abteilungen: Stellen und Zweige.
func (s *Store) GetDepartments(ctx context.Context) ([]domain.Department, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT "+departmentFelder+" FROM departments d ORDER BY d.name ASC")
	if err != nil {
		return nil, fmt.Errorf("GetDepartments failed: %w", err)
	}
	depts, err := departmentsAus(rows)
	if err != nil {
		return nil, fmt.Errorf("GetDepartments failed: %w", err)
	}
	return depts, nil
}

// GetDepartmentByID gibt eine Abteilung, nil, wenn es sie nicht gibt.
func (s *Store) GetDepartmentByID(ctx context.Context, id string) (*domain.Department, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT "+departmentFelder+" FROM departments d WHERE d.id = $1", id)
	if err != nil {
		return nil, fmt.Errorf("GetDepartmentByID failed: %w", err)
	}
	depts, err := departmentsAus(rows)
	if err != nil || len(depts) == 0 {
		return nil, err
	}
	return &depts[0], nil
}

// UpdateDepartment legt eine Abteilung an oder ändert sie: Name, Person, Vertretung,
// Beschreibung und ob sie Anträge zur Kenntnis bekommt. Die Art (Stelle oder Zweig) bleibt; neue
// Abteilungen sind Stellen. Offene Anfragen gehen an die neue Person (anfragenNachziehen). wer: von
// wem die Änderung kommt.
func (s *Store) UpdateDepartment(ctx context.Context, dept domain.Department, wer string) error {
	return s.inTransaktion(ctx, func(tx *sql.Tx) error {
		if err := tx.QueryRowContext(ctx, `
			INSERT INTO departments (id, name, manager_email, description, vertretung_email, zur_kenntnis)
			VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (id) DO UPDATE SET
				name = excluded.name,
				manager_email = excluded.manager_email,
				description = excluded.description,
				vertretung_email = excluded.vertretung_email,
				zur_kenntnis = excluded.zur_kenntnis
			RETURNING art`,
			dept.ID, dept.Name, dept.ManagerEmail, dept.Description, dept.Vertretung, dept.ZurKenntnis).
			Scan(&dept.Art); err != nil {
			return fmt.Errorf("UpdateDepartment failed: %w", err)
		}
		if dept.ManagerEmail == "" {
			return nil
		}
		return anfragenNachziehen(ctx, tx, dept, wer)
	})
}

// DeleteDepartment löscht eine Abteilung; ohne Treffer sql.ErrNoRows.
func (s *Store) DeleteDepartment(ctx context.Context, id string) error {
	ergebnis, err := s.db.ExecContext(ctx, "DELETE FROM departments WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("DeleteDepartment: %w", err)
	}
	if n, _ := ergebnis.RowsAffected(); n == 0 {
		return sql.ErrNoRows
	}
	return nil
}
