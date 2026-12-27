// mock_store.go – Testattrappe des Stores: Jede Methode ruft die Funktion auf, die der Test gesetzt hat.
// Hier stehen die Anträge, alles Weitere in den Dateien mock_store_*.go.
package store

import (
	"context"
	"time"

	"schul-orga/backend/internal/domain"
)

// MockStore implements Repository for testing purposes
type MockStore struct {
	CreateTaskWithAttachmentsFunc func(context.Context, domain.Task, []int, []domain.TaskApproval) (int, error)
	GetTasksByIDsFunc             func(ctx context.Context, ids []int) ([]domain.Task, error)
	GetTaskCountsFunc             func(ctx context.Context) (map[string]int, error)
	GetTasksPaginatedFunc         func(ctx context.Context, filter domain.TaskFilter, page, limit int) (*domain.PaginatedTasks, error)
	GetTaskByIDFunc               func(context.Context, int) (*domain.Task, error)
	UpdateTaskFunc                func(ctx context.Context, task domain.Task, anhaenge []int, stellen domain.Stellenwechsel, aenderung domain.Ereignis) error
	UpdateTaskStatusFunc          func(ctx context.Context, id int, bisher, status domain.TaskStatus, reason, wer string) error
	UpdateTasksStatusFunc         func(ctx context.Context, bisher map[int]domain.TaskStatus, status domain.TaskStatus, reason, wer string) (geaendert, anders []int, err error)
	FindSimilarTasksFunc          func(ctx context.Context, task domain.Task) ([]domain.Task, error)
	GetTaskByTrackingTokenFunc    func(ctx context.Context, token string) (*domain.Task, error)
	GetTasksByRequestorFunc       func(ctx context.Context, email string, limit int) ([]domain.Task, error)
	CreateTaskApprovalFunc        func(ctx context.Context, approval domain.TaskApproval, wer string) error
	GetTaskApprovalsFunc          func(ctx context.Context, taskID int) ([]domain.TaskApproval, error)
	DeleteTaskApprovalFunc        func(ctx context.Context, taskID int, role, wer string) error
	ArchiveTaskFunc               func(ctx context.Context, id int) (bool, error)
	ArchiveTasksFunc              func(ctx context.Context, ids []int) ([]int, error)
	UnarchiveTaskFunc             func(ctx context.Context, id int) error
	CreateAttachmentFunc          func(ctx context.Context, attachment domain.Attachment) (int, error)
	PingFunc                      func() error
	SaveSessionFunc               func(ctx context.Context, token, csrfToken, adresse string, ablauf time.Time) error
	GetSessionFunc                func(ctx context.Context, token string) (domain.Sitzung, error)
	ExtendSessionFunc             func(ctx context.Context, token string, ablauf time.Time) error
	DeleteSessionFunc             func(ctx context.Context, token string) error
	CleanupSessionsFunc           func(ctx context.Context) error
	GetAllRolesFunc               func(ctx context.Context) (map[string]string, error)
	UpdateUserRoleFunc            func(ctx context.Context, email string, role string) error
	SyncAdminsFunc                func(ctx context.Context, adminEmails []string) error
	GetDepartmentsFunc            func(ctx context.Context) ([]domain.Department, error)
	GetDepartmentByIDFunc         func(ctx context.Context, id string) (*domain.Department, error)
	UpdateDepartmentFunc          func(ctx context.Context, dept domain.Department, wer string) error
	DeleteDepartmentFunc          func(ctx context.Context, id string) error
	PopulateTaskDetailsFunc       func(ctx context.Context, tasks []domain.Task) error

	// WunschmatrixRepo mocks
	GetMatrixDataFunc  func(ctx context.Context, schoolYear string) (*domain.MatrixData, error)
	GetAllSubjectsFunc func(ctx context.Context) ([]domain.Subject, error)

	PlanungMock   // Attrappen für Zuteilungen und Stunden, siehe mock_store_zuteilung.go
	KommentarMock // Attrappen für Kommentare und interne Notizen, siehe mock_store_kommentar.go
	AntwortMock   // Attrappen für Link und Antwort der Stellen, siehe mock_store_antwort.go
	MeldungMock   // Attrappen für die offenen Meldungen, siehe mock_store_meldung.go
	KollegiumMock // das Kollegium im Speicher, siehe mock_store_kollegium.go
	KategorieMock // Attrappen für Kategorien und ihre Stellen, siehe mock_store_kategorie.go
}

func (m *MockStore) CreateTaskWithAttachments(ctx context.Context, task domain.Task, attachmentIDs []int, beteiligte []domain.TaskApproval) (int, error) {
	if m.CreateTaskWithAttachmentsFunc != nil {
		return m.CreateTaskWithAttachmentsFunc(ctx, task, attachmentIDs, beteiligte)
	}
	return 1, nil
}

func (m *MockStore) GetTaskCounts(ctx context.Context) (map[string]int, error) {
	if m.GetTaskCountsFunc != nil {
		return m.GetTaskCountsFunc(ctx)
	}
	return map[string]int{}, nil
}

func (m *MockStore) GetTasksPaginated(ctx context.Context, filter domain.TaskFilter, page, limit int) (*domain.PaginatedTasks, error) {
	if m.GetTasksPaginatedFunc != nil {
		return m.GetTasksPaginatedFunc(ctx, filter, page, limit)
	}
	return &domain.PaginatedTasks{Data: []domain.Task{}, Meta: domain.PaginationMeta{}}, nil
}

func (m *MockStore) GetTaskByID(ctx context.Context, id int) (*domain.Task, error) {
	if m.GetTaskByIDFunc != nil {
		return m.GetTaskByIDFunc(ctx, id)
	}
	return &domain.Task{}, nil
}

func (m *MockStore) UpdateTask(ctx context.Context, task domain.Task, anhaenge []int, stellen domain.Stellenwechsel, aenderung domain.Ereignis) error {
	if m.UpdateTaskFunc != nil {
		return m.UpdateTaskFunc(ctx, task, anhaenge, stellen, aenderung)
	}
	return nil
}

func (m *MockStore) UpdateTaskStatus(ctx context.Context, id int, bisher, status domain.TaskStatus, reason, wer string) error {
	if m.UpdateTaskStatusFunc != nil {
		return m.UpdateTaskStatusFunc(ctx, id, bisher, status, reason, wer)
	}
	return nil
}

func (m *MockStore) UpdateTasksStatus(ctx context.Context, bisher map[int]domain.TaskStatus, status domain.TaskStatus, reason, wer string) (geaendert, anders []int, err error) {
	if m.UpdateTasksStatusFunc != nil {
		return m.UpdateTasksStatusFunc(ctx, bisher, status, reason, wer)
	}
	return []int{}, []int{}, nil
}

func (m *MockStore) FindSimilarTasks(ctx context.Context, task domain.Task) ([]domain.Task, error) {
	if m.FindSimilarTasksFunc != nil {
		return m.FindSimilarTasksFunc(ctx, task)
	}
	return []domain.Task{}, nil
}

func (m *MockStore) GetTaskByTrackingToken(ctx context.Context, token string) (*domain.Task, error) {
	if m.GetTaskByTrackingTokenFunc != nil {
		return m.GetTaskByTrackingTokenFunc(ctx, token)
	}
	return &domain.Task{}, nil
}

func (m *MockStore) GetTasksByRequestor(ctx context.Context, email string, limit int) ([]domain.Task, error) {
	if m.GetTasksByRequestorFunc != nil {
		return m.GetTasksByRequestorFunc(ctx, email, limit)
	}
	return []domain.Task{}, nil
}

func (m *MockStore) CreateTaskApproval(ctx context.Context, approval domain.TaskApproval, wer string) error {
	if m.CreateTaskApprovalFunc != nil {
		return m.CreateTaskApprovalFunc(ctx, approval, wer)
	}
	return nil
}

func (m *MockStore) GetTaskApprovals(ctx context.Context, taskID int) ([]domain.TaskApproval, error) {
	if m.GetTaskApprovalsFunc != nil {
		return m.GetTaskApprovalsFunc(ctx, taskID)
	}
	return []domain.TaskApproval{}, nil
}

func (m *MockStore) DeleteTaskApproval(ctx context.Context, taskID int, role, wer string) error {
	if m.DeleteTaskApprovalFunc != nil {
		return m.DeleteTaskApprovalFunc(ctx, taskID, role, wer)
	}
	return nil
}

func (m *MockStore) ArchiveTask(ctx context.Context, id int) (bool, error) {
	if m.ArchiveTaskFunc != nil {
		return m.ArchiveTaskFunc(ctx, id)
	}
	return true, nil
}

func (m *MockStore) ArchiveTasks(ctx context.Context, ids []int) ([]int, error) {
	if m.ArchiveTasksFunc != nil {
		return m.ArchiveTasksFunc(ctx, ids)
	}
	return ids, nil
}

func (m *MockStore) UnarchiveTask(ctx context.Context, id int) error {
	if m.UnarchiveTaskFunc != nil {
		return m.UnarchiveTaskFunc(ctx, id)
	}
	return nil
}

func (m *MockStore) CreateAttachment(ctx context.Context, attachment domain.Attachment) (int, error) {
	if m.CreateAttachmentFunc != nil {
		return m.CreateAttachmentFunc(ctx, attachment)
	}
	return 1, nil
}

func (m *MockStore) Ping() error {
	if m.PingFunc != nil {
		return m.PingFunc()
	}
	return nil
}

func (m *MockStore) PopulateTaskDetails(ctx context.Context, tasks []domain.Task) error {
	if m.PopulateTaskDetailsFunc != nil {
		return m.PopulateTaskDetailsFunc(ctx, tasks)
	}
	return nil
}

func (m *MockStore) GetTasksByIDs(ctx context.Context, ids []int) ([]domain.Task, error) {
	if m.GetTasksByIDsFunc != nil {
		return m.GetTasksByIDsFunc(ctx, ids)
	}
	return nil, nil
}
