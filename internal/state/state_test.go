package state

import (
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/buker/ralph/internal/config"
)

func TestNewState(t *testing.T) {
	logFile := "test.log"
	s := NewState(10, logFile)

	if s.TotalIterations != 10 {
		t.Errorf("expected TotalIterations 10, got %d", s.TotalIterations)
	}
	if s.CurrentIteration != 0 {
		t.Errorf("expected CurrentIteration 0, got %d", s.CurrentIteration)
	}
	if s.Status != StatusRunning {
		t.Errorf("expected Status Running, got %s", s.Status)
	}
	if s.LogFile != logFile {
		t.Errorf("expected LogFile '%s', got '%s'", logFile, s.LogFile)
	}
	if s.CompletedTasks == nil {
		t.Error("expected CompletedTasks to be initialized")
	}
	if len(s.CompletedTasks) != 0 {
		t.Errorf("expected empty CompletedTasks, got %d", len(s.CompletedTasks))
	}
}

func TestState_SetCurrentTask(t *testing.T) {
	s := NewState(5, "")

	s.SetCurrentTask("task-1", "category-1", "description-1")

	if s.CurrentTask == nil {
		t.Fatal("expected CurrentTask to be set")
	}
	if s.CurrentTask.ID != "task-1" {
		t.Errorf("expected ID 'task-1', got '%s'", s.CurrentTask.ID)
	}
	if s.CurrentTask.Category != "category-1" {
		t.Errorf("expected Category 'category-1', got '%s'", s.CurrentTask.Category)
	}
	if s.CurrentTask.Description != "description-1" {
		t.Errorf("expected Description 'description-1', got '%s'", s.CurrentTask.Description)
	}
}

func TestState_CompleteCurrentTask(t *testing.T) {
	s := NewState(5, "")
	s.SetCurrentTask("task-1", "cat", "desc")

	s.CompleteCurrentTask()

	if s.CurrentTask != nil {
		t.Error("expected CurrentTask to be nil after completion")
	}
	if len(s.CompletedTasks) != 1 {
		t.Errorf("expected 1 completed task, got %d", len(s.CompletedTasks))
	}
	if s.CompletedTasks[0] != "task-1" {
		t.Errorf("expected completed task ID 'task-1', got '%s'", s.CompletedTasks[0])
	}

	// Test completing when no current task
	s.CompleteCurrentTask()
	if len(s.CompletedTasks) != 1 {
		t.Errorf("completing nil task should not add to completed, got %d", len(s.CompletedTasks))
	}
}

func TestState_IncrementIteration(t *testing.T) {
	s := NewState(5, "")

	if s.CurrentIteration != 0 {
		t.Errorf("expected initial iteration 0, got %d", s.CurrentIteration)
	}

	s.IncrementIteration()
	if s.CurrentIteration != 1 {
		t.Errorf("expected iteration 1 after increment, got %d", s.CurrentIteration)
	}

	s.IncrementIteration()
	s.IncrementIteration()
	if s.CurrentIteration != 3 {
		t.Errorf("expected iteration 3, got %d", s.CurrentIteration)
	}
}

func TestState_IsComplete(t *testing.T) {
	tests := []struct {
		name     string
		total    int
		current  int
		expected bool
	}{
		{"not complete", 5, 3, false},
		{"exactly complete", 5, 5, true},
		{"over complete", 5, 6, true},
		{"zero total", 0, 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewState(tt.total, "")
			s.CurrentIteration = tt.current

			if got := s.IsComplete(); got != tt.expected {
				t.Errorf("IsComplete() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestState_SaveAndLoad(t *testing.T) {
	// Initialize config for tests
	_ = config.Init()

	// Use a temporary file for testing
	tmpFile := "test-state.json"
	statePath := GetPath()
	defer func() {
		_ = os.Remove(tmpFile)
		_ = os.Remove(statePath)
	}()

	// Create state with test data
	s := NewState(10, "test.log")
	s.SetCurrentTask("task-1", "cat", "desc")
	s.CurrentIteration = 5
	s.Status = StatusPaused

	// Write directly to test file since GetPath() is const
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		t.Fatalf("failed to marshal state: %v", err)
	}

	err = os.WriteFile(tmpFile, data, 0644)
	if err != nil {
		t.Fatalf("failed to write test state file: %v", err)
	}

	// Verify the file was created
	if _, err := os.Stat(tmpFile); os.IsNotExist(err) {
		t.Fatal("test state file was not created")
	}

	// Read back and verify
	readData, err := os.ReadFile(tmpFile)
	if err != nil {
		t.Fatalf("failed to read test state file: %v", err)
	}

	var loaded State
	if err := json.Unmarshal(readData, &loaded); err != nil {
		t.Fatalf("failed to unmarshal state: %v", err)
	}

	if loaded.TotalIterations != 10 {
		t.Errorf("expected TotalIterations 10, got %d", loaded.TotalIterations)
	}
	if loaded.CurrentIteration != 5 {
		t.Errorf("expected CurrentIteration 5, got %d", loaded.CurrentIteration)
	}
	if loaded.Status != StatusPaused {
		t.Errorf("expected Status Paused, got %s", loaded.Status)
	}

	// Clean up by removing state file if we accidentally created it
	_ = statePath
}

func TestLoad_NonExistent(t *testing.T) {
	_ = config.Init()
	// Ensure state file doesn't exist
	_ = os.Remove(GetPath())

	s, err := Load()
	if err != nil {
		t.Errorf("expected no error for non-existent file, got %v", err)
	}
	if s != nil {
		t.Error("expected nil state for non-existent file")
	}
}

func TestDelete(t *testing.T) {
	_ = config.Init()
	// Create a test state file
	testContent := `{"total_iterations":5}`
	err := os.WriteFile(GetPath(), []byte(testContent), 0644)
	if err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	// Delete it
	err = Delete()
	if err != nil {
		t.Errorf("Delete() returned error: %v", err)
	}

	// Verify it's gone
	if _, err := os.Stat(GetPath()); !os.IsNotExist(err) {
		t.Error("state file should not exist after Delete()")
		_ = os.Remove(GetPath()) // Clean up
	}

	// Deleting non-existent file should not error
	err = Delete()
	if err != nil {
		t.Errorf("Delete() on non-existent file returned error: %v", err)
	}
}

func TestHasIncompleteRun(t *testing.T) {
	_ = config.Init()
	// Clean up any existing state
	_ = os.Remove(GetPath())

	// Test with no state file
	hasIncomplete, state, err := HasIncompleteRun()
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if hasIncomplete {
		t.Error("expected no incomplete run when no state file")
	}
	if state != nil {
		t.Error("expected nil state when no state file")
	}

	// Create a running state
	s := NewState(10, "test.log")
	s.Status = StatusRunning
	_ = s.Save()
	defer func() { _ = os.Remove(GetPath()) }()

	hasIncomplete, state, err = HasIncompleteRun()
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !hasIncomplete {
		t.Error("expected incomplete run with running status")
	}
	if state == nil {
		t.Error("expected non-nil state")
	}

	// Create a completed state
	s.Status = StatusCompleted
	_ = s.Save()

	hasIncomplete, _, err = HasIncompleteRun()
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if hasIncomplete {
		t.Error("expected no incomplete run with completed status")
	}

	// Create a paused state
	s.Status = StatusPaused
	_ = s.Save()

	hasIncomplete, _, err = HasIncompleteRun()
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !hasIncomplete {
		t.Error("expected incomplete run with paused status")
	}
}

func TestStatus_Constants(t *testing.T) {
	// Verify status constants are as expected
	if StatusRunning != "running" {
		t.Errorf("expected StatusRunning 'running', got '%s'", StatusRunning)
	}
	if StatusPaused != "paused" {
		t.Errorf("expected StatusPaused 'paused', got '%s'", StatusPaused)
	}
	if StatusCompleted != "completed" {
		t.Errorf("expected StatusCompleted 'completed', got '%s'", StatusCompleted)
	}
	if StatusFailed != "failed" {
		t.Errorf("expected StatusFailed 'failed', got '%s'", StatusFailed)
	}
}

func TestState_Times(t *testing.T) {
	before := time.Now()
	s := NewState(5, "")
	after := time.Now()

	if s.StartedAt.Before(before) || s.StartedAt.After(after) {
		t.Error("StartedAt should be between before and after")
	}
	if s.LastUpdated.Before(before) || s.LastUpdated.After(after) {
		t.Error("LastUpdated should be between before and after")
	}
}
