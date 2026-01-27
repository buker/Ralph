package hooks

import (
	"time"
)

// EventType represents the type of hook event
type EventType string

const (
	EventSessionStart EventType = "SessionStart"
	EventPreToolUse   EventType = "PreToolUse"
	EventPostToolUse  EventType = "PostToolUse"
	EventStop         EventType = "Stop"
)

// Event represents a hook event from Claude
// Now populated from log parsing instead of events.jsonl
type Event struct {
	Timestamp time.Time `json:"ts"`
	Type      EventType `json:"event"`
	Tool      string    `json:"tool,omitempty"`
	Success   bool      `json:"success,omitempty"`
}
