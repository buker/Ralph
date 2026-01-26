package prd

import (
	"os"
	"testing"

	"github.com/buker/ralph/internal/config"
)

func TestTask(t *testing.T) {
	task := Task{
		ID:          "test-1",
		Category:    "testing",
		Description: "Test task",
		Passes:      false,
		Priority:    1,
	}

	if task.ID != "test-1" {
		t.Errorf("expected ID 'test-1', got '%s'", task.ID)
	}
	if task.Passes {
		t.Error("expected Passes to be false")
	}
}

func TestPRD_GetNextTask(t *testing.T) {
	tests := []struct {
		name     string
		prd      *PRD
		wantID   string
		wantNil  bool
	}{
		{
			name: "returns first incomplete task",
			prd: &PRD{
				Tasks: []Task{
					{ID: "task-1", Passes: true},
					{ID: "task-2", Passes: false},
					{ID: "task-3", Passes: false},
				},
			},
			wantID:  "task-2",
			wantNil: false,
		},
		{
			name: "returns nil when all complete",
			prd: &PRD{
				Tasks: []Task{
					{ID: "task-1", Passes: true},
					{ID: "task-2", Passes: true},
				},
			},
			wantNil: true,
		},
		{
			name: "returns nil for empty PRD",
			prd: &PRD{
				Tasks: []Task{},
			},
			wantNil: true,
		},
		{
			name: "returns first task when none complete",
			prd: &PRD{
				Tasks: []Task{
					{ID: "task-1", Passes: false},
					{ID: "task-2", Passes: false},
				},
			},
			wantID:  "task-1",
			wantNil: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.prd.GetNextTask()
			if tt.wantNil {
				if got != nil {
					t.Errorf("expected nil, got task with ID '%s'", got.ID)
				}
				return
			}
			if got == nil {
				t.Fatal("expected non-nil task, got nil")
			}
			if got.ID != tt.wantID {
				t.Errorf("expected ID '%s', got '%s'", tt.wantID, got.ID)
			}
		})
	}
}

func TestPRD_GetTaskByID(t *testing.T) {
	prd := &PRD{
		Tasks: []Task{
			{ID: "task-1", Description: "First"},
			{ID: "task-2", Description: "Second"},
			{ID: "task-3", Description: "Third"},
		},
	}

	tests := []struct {
		name    string
		id      string
		wantNil bool
		wantDesc string
	}{
		{"finds existing task", "task-2", false, "Second"},
		{"returns nil for non-existent", "task-99", true, ""},
		{"finds first task", "task-1", false, "First"},
		{"finds last task", "task-3", false, "Third"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := prd.GetTaskByID(tt.id)
			if tt.wantNil {
				if got != nil {
					t.Errorf("expected nil, got task with ID '%s'", got.ID)
				}
				return
			}
			if got == nil {
				t.Fatal("expected non-nil task, got nil")
			}
			if got.Description != tt.wantDesc {
				t.Errorf("expected description '%s', got '%s'", tt.wantDesc, got.Description)
			}
		})
	}
}

func TestPRD_CountCompleted(t *testing.T) {
	tests := []struct {
		name string
		prd  *PRD
		want int
	}{
		{
			name: "counts completed tasks",
			prd: &PRD{
				Tasks: []Task{
					{ID: "1", Passes: true},
					{ID: "2", Passes: false},
					{ID: "3", Passes: true},
				},
			},
			want: 2,
		},
		{
			name: "returns 0 for no completed",
			prd: &PRD{
				Tasks: []Task{
					{ID: "1", Passes: false},
					{ID: "2", Passes: false},
				},
			},
			want: 0,
		},
		{
			name: "returns 0 for empty PRD",
			prd: &PRD{
				Tasks: []Task{},
			},
			want: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.prd.CountCompleted()
			if got != tt.want {
				t.Errorf("expected %d, got %d", tt.want, got)
			}
		})
	}
}

func TestPRD_CountTotal(t *testing.T) {
	tests := []struct {
		name string
		prd  *PRD
		want int
	}{
		{
			name: "counts all tasks",
			prd: &PRD{
				Tasks: []Task{{}, {}, {}},
			},
			want: 3,
		},
		{
			name: "returns 0 for empty",
			prd:  &PRD{Tasks: []Task{}},
			want: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.prd.CountTotal()
			if got != tt.want {
				t.Errorf("expected %d, got %d", tt.want, got)
			}
		})
	}
}

func TestLoad(t *testing.T) {
	// Initialize config for tests
	_ = config.Init()

	// Create a temporary PRD file for testing at default path
	content := `{"tasks":[{"id":"test-1","category":"test","description":"Test task","passes":false}]}`
	prdPath := GetPath()

	defer func() {
		// Clean up test file
		_ = os.Remove(prdPath)
	}()

	// Write test file at the configured path
	err := os.WriteFile(prdPath, []byte(content), 0644)
	if err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	// Test loading
	prd, err := Load()
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}
	if prd == nil {
		t.Fatal("expected non-nil PRD")
	}
	if len(prd.Tasks) != 1 {
		t.Errorf("expected 1 task, got %d", len(prd.Tasks))
	}
}

func TestExists(t *testing.T) {
	// Initialize config for tests
	_ = config.Init()

	// Test that Exists() returns false when file doesn't exist
	prdPath := GetPath()
	_ = os.Remove(prdPath) // ensure it doesn't exist

	if Exists() {
		t.Error("expected Exists() to return false when file doesn't exist")
	}

	// Create the file and verify Exists() returns true
	err := os.WriteFile(prdPath, []byte(`{"tasks":[]}`), 0644)
	if err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}
	defer func() { _ = os.Remove(prdPath) }()

	if !Exists() {
		t.Error("expected Exists() to return true when file exists")
	}
}
