package db

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/aresrolls/task-cli/pkg/task"
)

func TestInit(t *testing.T) {
	tempDir := t.TempDir()

	// Override the user's home directory for testing
	originalHomeDir := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", originalHomeDir)

	db, err := Init()
	if err != nil {
		t.Fatalf("Failed to initialize DB: %v", err)
	}
	defer db.Close()

	// Check if the database file was created
	dbPath := filepath.Join(tempDir, ".task-cli", dbFileName)
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		t.Fatalf("Database file was not created at %s", dbPath)
	}
}

func TestAddAndGetTasks(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Add a task
	taskDesc := "Test Task"
	addedTask, err := db.AddTask(taskDesc)
	if err != nil {
		t.Fatalf("Failed to add task: %v", err)
	}

	if addedTask.Desc != taskDesc {
		t.Errorf("Expected task description %q, got %q", taskDesc, addedTask.Desc)
	}

	// Add second task
	secondTaskDesc := "Second Task"
	secondTask, err := db.AddTask(secondTaskDesc)
	if err != nil {
		t.Fatalf("Failed to add second task: %v", err)
	}

	// Verify IDs are sequential
	if secondTask.ID != addedTask.ID+1 {
		t.Errorf("Expected second task ID %d, got %d", addedTask.ID+1, secondTask.ID)
	}

	// Retrieve tasks
	tasks, err := db.GetAllTasks()
	if err != nil {
		t.Fatalf("Failed to get all tasks: %v", err)
	}

	if len(tasks) != 2 {
		t.Errorf("Expected 2 tasks, got %d", len(tasks))
	}
}

func setupTestDB(t *testing.T) *DB {
	tempDir := t.TempDir()

	// Override the user's home directory for testing
	originalHomeDir := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", originalHomeDir)

	db, err := Init()
	if err != nil {
		t.Fatalf("Failed to initialize DB: %v", err)
	}

	return db
}

func TestCompleteTask(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Add a task
	taskDesc := "Task to be completed"
	addedTask, err := db.AddTask(taskDesc)
	if err != nil {
		t.Fatalf("Failed to add task: %v", err)
	}

	// Complete the task
	err = db.CompleteTask(addedTask.ID)
	if err != nil {
		t.Fatalf("Failed to complete task: %v", err)
	}

	// Retrieve the task and verify it's completed
	tasks, err := db.GetAllTasks()
	if err != nil {
		t.Fatalf("Failed to get all tasks: %v", err)
	}

	var completedTask *task.Task
	for _, tsk := range tasks {
		if tsk.ID == addedTask.ID {
			completedTask = tsk
			break
		}
	}

	if completedTask == nil {
		t.Fatalf("Completed task not found")
	}

	if !completedTask.Compl {
		t.Errorf("Expected task to be marked as completed")
	}
}

func TestCompleteTaskByDesc(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Add a task
	taskDesc := "Task to be completed by description"
	_, err := db.AddTask(taskDesc)
	if err != nil {
		t.Fatalf("Failed to add task: %v", err)
	}

	// Complete the task by description
	err = db.CompleteTaskByDesc(taskDesc)
	if err != nil {
		t.Fatalf("Failed to complete task by description: %v", err)
	}

	// Retrieve the task and verify it's completed
	tasks, err := db.GetAllTasks()
	if err != nil {
		t.Fatalf("Failed to get all tasks: %v", err)
	}

	var completedTask *task.Task
	for _, tsk := range tasks {
		if tsk.Desc == taskDesc {
			completedTask = tsk
			break
		}
	}

	if completedTask == nil {
		t.Fatalf("Completed task not found")
	}

	if !completedTask.Compl {
		t.Errorf("Expected task to be marked as completed")
	}
}

func TestCompleteNonExistentTask(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Try to complete a non-existent task by ID
	err := db.CompleteTask(999)
	if err == nil {
		t.Fatalf("Expected error when completing non-existent task by ID, got nil")
	}

	// Try to complete a non-existent task by description
	err = db.CompleteTaskByDesc("Non-existent task")
	if err == nil {
		t.Fatalf("Expected error when completing non-existent task by description, got nil")
	}
}

func TestDeleteNonexistingTask(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Try to delete a non-existent task
	err := db.DeleteTask(12345)
	if err == nil {
		t.Fatalf("Expected error when deleting non-existent task, got nil")
	}
}
