package prd

import (
	"encoding/json"
	"os"

	"github.com/buker/ralph/internal/config"
)

// Task represents a single task in the PRD
type Task struct {
	ID          string `json:"id"`
	Category    string `json:"category"`
	Description string `json:"description"`
	Passes      bool   `json:"passes"`
	Priority    int    `json:"priority,omitempty"`
}

// PRD represents the full PRD structure
type PRD struct {
	Tasks []Task `json:"tasks"`
}

// Load reads and parses the PRD file
func Load() (*PRD, error) {
	data, err := os.ReadFile(config.GetPRDPath())
	if err != nil {
		return nil, err
	}

	var prd PRD
	if err := json.Unmarshal(data, &prd); err != nil {
		return nil, err
	}

	return &prd, nil
}

// GetNextTask returns the first task where passes is false
func (p *PRD) GetNextTask() *Task {
	for i := range p.Tasks {
		if !p.Tasks[i].Passes {
			return &p.Tasks[i]
		}
	}
	return nil
}

// GetTaskByID finds a task by its ID
func (p *PRD) GetTaskByID(id string) *Task {
	for i := range p.Tasks {
		if p.Tasks[i].ID == id {
			return &p.Tasks[i]
		}
	}
	return nil
}

// CountCompleted returns the number of completed tasks
func (p *PRD) CountCompleted() int {
	count := 0
	for _, task := range p.Tasks {
		if task.Passes {
			count++
		}
	}
	return count
}

// CountTotal returns the total number of tasks
func (p *PRD) CountTotal() int {
	return len(p.Tasks)
}

// Exists checks if the PRD file exists
func Exists() bool {
	_, err := os.Stat(config.GetPRDPath())
	return err == nil
}

// GetPath returns the configured PRD file path
func GetPath() string {
	return config.GetPRDPath()
}
