package store

import (
	"context"
	"testing"

	"schul-orga/backend/internal/domain"
)

func TestCreateAndGetTask(t *testing.T) {
	s := NewTestStore(t)

	task := domain.Task{
		Title:          "Test Task",
		Description:    "Test Description",
		Class:          "9a",
		TeacherCode:    "TEST",
		Category:       "Sonstiges",
		RequestorEmail: "test@schule.test",
		Status:         domain.StatusOpen,
	}

	id, err := s.CreateTaskWithAttachments(context.Background(), task, nil, nil)
	if err != nil {
		t.Fatalf("CreateTask failed: %v", err)
	}

	if id == 0 {
		t.Errorf("Expected non-zero ID, got %d", id)
	}

	liste, err := s.GetTasksPaginated(context.Background(), domain.TaskFilter{}, 1, 20)
	if err != nil {
		t.Fatalf("GetTasksPaginated failed: %v", err)
	}
	tasks := liste.Data

	if len(tasks) != 1 {
		t.Errorf("Expected 1 task, got %d", len(tasks))
	}

	if tasks[0].Title != task.Title {
		t.Errorf("Expected title %q, got %q", task.Title, tasks[0].Title)
	}
}

func TestUpdateTaskStatus(t *testing.T) {
	s := NewTestStore(t)
	task := domain.Task{Title: "Status Test", TeacherCode: "T", RequestorEmail: "e", Status: domain.StatusOpen}
	id, _ := s.CreateTaskWithAttachments(context.Background(), task, nil, nil)

	err := s.UpdateTaskStatus(context.Background(), id, domain.StatusOpen, domain.StatusApproved, "", "sl@schule.test")
	if err != nil {
		t.Fatalf("UpdateTaskStatus failed: %v", err)
	}

	updatedTask, err := s.GetTaskByID(context.Background(), id)
	if err != nil {
		t.Fatalf("GetTaskByID failed: %v", err)
	}

	if updatedTask.Status != domain.StatusApproved {
		t.Errorf("Expected status %q, got %q", domain.StatusApproved, updatedTask.Status)
	}

	if updatedTask.DecisionAt == nil {
		t.Error("Expected DecisionAt to be set")
	}
}
