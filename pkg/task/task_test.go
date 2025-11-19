package task

import (
	"testing"
	"time"
)

func TestNewTask(t *testing.T) {
	task := NewTask(1, "Learn Go")

	if task.ID != 1 {
		t.Errorf("Expected ID 1, got %d", task.ID)
	}

	if task.Desc != "Learn Go" {
		t.Errorf("Expected description 'Learn Go', got '%s'", task.Desc)
	}
	
	if task.Compl {
		t.Error("New task should not be completed")
	}

	if task.ComAt != nil {
		t.Error("New task should have nil ComAt")
	}
}

func TestComplete(t *testing.T) {
	task := NewTask(1, "Test task")

	beforeComplete := time.Now()
	task.Complete()
	afterComplete := time.Now()

	if !task.Compl {
		t.Error("Task should be marked as completed")
	}

	if task.ComAt == nil {
		t.Fatal("ComAt should not be nil")
	}

	if task.ComAt.Before(beforeComplete) || task.ComAt.After(afterComplete) {
		t.Error("ComAt timestamp is outside expected range")
	}

	firstCompletionTime := *task.ComAt
	task.Complete()
	if *task.ComAt != firstCompletionTime {
		t.Error("Calling Complete twice should now change ComAt")
	}
}
