package state

import (
	"encoding/json"
	"errors"
	"os"
	"time"

	"github.com/buker/ralph/internal/config"
)

// Status represents the current run status
type Status string

const (
	StatusRunning   Status = "running"
	StatusPaused    Status = "paused"
	StatusCompleted Status = "completed"
	StatusFailed    Status = "failed"
)

// CurrentTask represents the task being worked on
type CurrentTask struct {
	ID          string `json:"id"`
	Category    string `json:"category"`
	Description string `json:"description"`
}

// State represents the persisted state of a ralph run
type State struct {
	TotalIterations   int          `json:"total_iterations"`
	CurrentIteration  int          `json:"current_iteration"`
	StartedAt         time.Time    `json:"started_at"`
	LastUpdated       time.Time    `json:"last_updated"`
	CurrentTask       *CurrentTask `json:"current_task,omitempty"`
	CompletedTasks    []string     `json:"completed_tasks"`
	Status            Status       `json:"status"`
	LogFile           string       `json:"log_file,omitempty"`
}

// NewState creates a new state for a fresh run
func NewState(totalIterations int, logFile string) *State {
	now := time.Now()
	return &State{
		TotalIterations:  totalIterations,
		CurrentIteration: 0,
		StartedAt:        now,
		LastUpdated:      now,
		CompletedTasks:   []string{},
		Status:           StatusRunning,
		LogFile:          logFile,
	}
}

// Load reads state from the state file
func Load() (*State, error) {
	data, err := os.ReadFile(config.GetStatePath())
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}

	var state State
	if err := json.Unmarshal(data, &state); err != nil {
		return nil, err
	}

	return &state, nil
}

// Save writes the current state to the state file atomically
func (s *State) Save() error {
	s.LastUpdated = time.Now()

	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}

	statePath := config.GetStatePath()

	// Write to temp file first, then rename atomically
	tempFile := statePath + ".tmp"
	if err := os.WriteFile(tempFile, data, 0600); err != nil {
		return err
	}

	// Atomic rename
	if err := os.Rename(tempFile, statePath); err != nil {
		_ = os.Remove(tempFile) // Clean up temp file on failure
		return err
	}

	return nil
}

// Delete removes the state file
func Delete() error {
	err := os.Remove(config.GetStatePath())
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

// GetPath returns the configured state file path
func GetPath() string {
	return config.GetStatePath()
}

// SetCurrentTask updates the current task being worked on
func (s *State) SetCurrentTask(id, category, description string) {
	s.CurrentTask = &CurrentTask{
		ID:          id,
		Category:    category,
		Description: description,
	}
}

// CompleteCurrentTask marks the current task as completed
func (s *State) CompleteCurrentTask() {
	if s.CurrentTask != nil {
		s.CompletedTasks = append(s.CompletedTasks, s.CurrentTask.ID)
		s.CurrentTask = nil
	}
}

// IncrementIteration moves to the next iteration
func (s *State) IncrementIteration() {
	s.CurrentIteration++
}

// IsComplete returns true if all iterations are done
func (s *State) IsComplete() bool {
	return s.CurrentIteration >= s.TotalIterations
}

// HasIncompleteRun checks if there's a previous incomplete run
func HasIncompleteRun() (bool, *State, error) {
	state, err := Load()
	if err != nil {
		return false, nil, err
	}
	if state == nil {
		return false, nil, nil
	}

	if state.Status == StatusRunning || state.Status == StatusPaused {
		return true, state, nil
	}

	return false, nil, nil
}
