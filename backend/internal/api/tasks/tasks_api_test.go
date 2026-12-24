package tasks

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"schul-orga/backend/internal/domain"
)

func TestAPI_GetTasks_Success(t *testing.T) {
	h, m := setupTestHandler()

	mockTasks := []domain.Task{
		{ID: 1, Title: "Task 1", Status: domain.StatusOpen},
		{ID: 2, Title: "Task 2", Status: domain.StatusApproved},
	}

	m.GetTasksPaginatedFunc = func(ctx context.Context, filter domain.TaskFilter, page, limit int) (*domain.PaginatedTasks, error) {
		return &domain.PaginatedTasks{
			Data: mockTasks,
			Meta: domain.PaginationMeta{
				CurrentPage: page,
				TotalItems:  2,
			},
		}, nil
	}

	m.GetTaskCountsFunc = func(ctx context.Context) (map[string]int, error) {
		return map[string]int{
			"All":      2,
			"Open":     1,
			"Approved": 1,
		}, nil
	}

	req, _ := http.NewRequest("GET", "/tasks?page=1&limit=10", nil)
	w := httptest.NewRecorder()

	h.GetTasks(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200 OK, got %d", w.Code)
	}

	var resp TaskListResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if len(resp.Data) != 2 {
		t.Errorf("Expected 2 tasks, got %d", len(resp.Data))
	}
	if resp.Counts["All"] != 2 {
		t.Errorf("Expected count All=2, got %d", resp.Counts["All"])
	}
}
