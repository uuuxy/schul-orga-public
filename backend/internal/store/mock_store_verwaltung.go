// mock_store_verwaltung.go – der andere Teil der Testattrappe aus mock_store.go: Sitzungen, Rollen,
// Abteilungen und Planung.
package store

import (
	"context"
	"database/sql"
	"time"

	"schul-orga/backend/internal/domain"
)

func (m *MockStore) SaveSession(ctx context.Context, token, csrfToken, adresse string, ablauf time.Time) error {
	if m.SaveSessionFunc != nil {
		return m.SaveSessionFunc(ctx, token, csrfToken, adresse, ablauf)
	}
	return nil
}

func (m *MockStore) GetSession(ctx context.Context, token string) (domain.Sitzung, error) {
	if m.GetSessionFunc != nil {
		return m.GetSessionFunc(ctx, token)
	}
	return domain.Sitzung{}, sql.ErrNoRows
}

func (m *MockStore) ExtendSession(ctx context.Context, token string, ablauf time.Time) error {
	if m.ExtendSessionFunc != nil {
		return m.ExtendSessionFunc(ctx, token, ablauf)
	}
	return nil
}

func (m *MockStore) DeleteSession(ctx context.Context, token string) error {
	if m.DeleteSessionFunc != nil {
		return m.DeleteSessionFunc(ctx, token)
	}
	return nil
}

func (m *MockStore) CleanupSessions(ctx context.Context) error {
	if m.CleanupSessionsFunc != nil {
		return m.CleanupSessionsFunc(ctx)
	}
	return nil
}

func (m *MockStore) GetAllRoles(ctx context.Context) (map[string]string, error) {
	if m.GetAllRolesFunc != nil {
		return m.GetAllRolesFunc(ctx)
	}
	return map[string]string{}, nil
}

func (m *MockStore) UpdateUserRole(ctx context.Context, email string, role string) error {
	if m.UpdateUserRoleFunc != nil {
		return m.UpdateUserRoleFunc(ctx, email, role)
	}
	return nil
}

func (m *MockStore) SyncAdmins(ctx context.Context, adminEmails []string) error {
	if m.SyncAdminsFunc != nil {
		return m.SyncAdminsFunc(ctx, adminEmails)
	}
	return nil
}

func (m *MockStore) GetDepartments(ctx context.Context) ([]domain.Department, error) {
	if m.GetDepartmentsFunc != nil {
		return m.GetDepartmentsFunc(ctx)
	}
	return []domain.Department{}, nil
}

func (m *MockStore) GetDepartmentByID(ctx context.Context, id string) (*domain.Department, error) {
	if m.GetDepartmentByIDFunc != nil {
		return m.GetDepartmentByIDFunc(ctx, id)
	}
	return &domain.Department{}, nil
}

func (m *MockStore) UpdateDepartment(ctx context.Context, dept domain.Department, wer string) error {
	if m.UpdateDepartmentFunc != nil {
		return m.UpdateDepartmentFunc(ctx, dept, wer)
	}
	return nil
}

func (m *MockStore) DeleteDepartment(ctx context.Context, id string) error {
	if m.DeleteDepartmentFunc != nil {
		return m.DeleteDepartmentFunc(ctx, id)
	}
	return nil
}

func (m *MockStore) GetMatrixData(ctx context.Context, schoolYear string) (*domain.MatrixData, error) {
	if m.GetMatrixDataFunc != nil {
		return m.GetMatrixDataFunc(ctx, schoolYear)
	}
	return &domain.MatrixData{}, nil
}

func (m *MockStore) GetAllSubjects(ctx context.Context) ([]domain.Subject, error) {
	if m.GetAllSubjectsFunc != nil {
		return m.GetAllSubjectsFunc(ctx)
	}
	return []domain.Subject{}, nil
}
