package hooks

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/buker/ralph/internal/config"
	"github.com/fsnotify/fsnotify"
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
type Event struct {
	Timestamp  time.Time `json:"ts"`
	Type       EventType `json:"event"`
	Tool       string    `json:"tool,omitempty"`
	Command    string    `json:"command,omitempty"`
	DurationMs int       `json:"duration_ms,omitempty"`
	Success    bool      `json:"success,omitempty"`
	SessionID  string    `json:"session_id,omitempty"`
}

// UnmarshalJSON implements custom JSON unmarshaling for Event
func (e *Event) UnmarshalJSON(data []byte) error {
	type Alias Event
	aux := &struct {
		Timestamp string `json:"ts"`
		*Alias
	}{
		Alias: (*Alias)(e),
	}

	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}

	if aux.Timestamp != "" {
		t, err := time.Parse(time.RFC3339, aux.Timestamp)
		if err != nil {
			return err
		}
		e.Timestamp = t
	}

	return nil
}

// Watcher watches the events file for new events
type Watcher struct {
	eventsPath    string
	watcher       *fsnotify.Watcher
	file          *os.File
	reader        *bufio.Reader
	offset        int64
	eventChan     chan Event
	errorChan     chan error
	done          chan struct{}
	droppedEvents int64 // count of events dropped due to full channel
}

// NewWatcher creates a new event watcher
func NewWatcher() (*Watcher, error) {
	eventsPath := config.GetEventsPath()

	// Create fsnotify watcher
	fsWatcher, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, fmt.Errorf("failed to create file watcher: %w", err)
	}

	w := &Watcher{
		eventsPath: eventsPath,
		watcher:    fsWatcher,
		eventChan:  make(chan Event, 100),
		errorChan:  make(chan error, 10),
		done:       make(chan struct{}),
	}

	return w, nil
}

// Start begins watching the events file
func (w *Watcher) Start() error {
	// Ensure events directory exists
	eventsDir := config.GetEventsDir()
	if err := os.MkdirAll(eventsDir, 0755); err != nil {
		return fmt.Errorf("failed to create events directory: %w", err)
	}

	// Create events file if it doesn't exist
	if _, err := os.Stat(w.eventsPath); os.IsNotExist(err) {
		f, err := os.Create(w.eventsPath)
		if err != nil {
			return fmt.Errorf("failed to create events file: %w", err)
		}
		_ = f.Close()
	}

	// Open the events file for reading
	var err error
	w.file, err = os.Open(w.eventsPath)
	if err != nil {
		return fmt.Errorf("failed to open events file: %w", err)
	}

	// Seek to end to only read new events
	w.offset, err = w.file.Seek(0, io.SeekEnd)
	if err != nil {
		_ = w.file.Close()
		return fmt.Errorf("failed to seek to end of events file: %w", err)
	}

	w.reader = bufio.NewReader(w.file)

	// Add the events file to the watcher
	if err := w.watcher.Add(w.eventsPath); err != nil {
		_ = w.file.Close()
		return fmt.Errorf("failed to watch events file: %w", err)
	}

	// Start the watching goroutine
	go w.watch()

	return nil
}

// watch handles file system events and reads new lines
func (w *Watcher) watch() {
	defer close(w.eventChan)
	defer close(w.errorChan)

	for {
		select {
		case <-w.done:
			return

		case event, ok := <-w.watcher.Events:
			if !ok {
				return
			}

			if event.Op&fsnotify.Write == fsnotify.Write {
				w.readNewEvents()
			}

		case err, ok := <-w.watcher.Errors:
			if !ok {
				return
			}
			select {
			case w.errorChan <- err:
			default:
			}
		}
	}
}

// readNewEvents reads any new lines from the events file
func (w *Watcher) readNewEvents() {
	for {
		line, err := w.reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				return
			}
			select {
			case w.errorChan <- err:
			default:
			}
			return
		}

		if line == "" || line == "\n" {
			continue
		}

		var event Event
		if err := json.Unmarshal([]byte(line), &event); err != nil {
			// Skip invalid JSON lines
			continue
		}

		select {
		case w.eventChan <- event:
		default:
			// Drop event if channel is full, track for debugging
			w.droppedEvents++
		}
	}
}

// Events returns the channel for receiving events
func (w *Watcher) Events() <-chan Event {
	return w.eventChan
}

// Errors returns the channel for receiving errors
func (w *Watcher) Errors() <-chan error {
	return w.errorChan
}

// DroppedEvents returns the count of events dropped due to full channel
func (w *Watcher) DroppedEvents() int64 {
	return w.droppedEvents
}

// Stop stops watching and cleans up resources
func (w *Watcher) Stop() error {
	close(w.done)

	var errs []error

	if w.watcher != nil {
		if err := w.watcher.Close(); err != nil {
			errs = append(errs, err)
		}
	}

	if w.file != nil {
		if err := w.file.Close(); err != nil {
			errs = append(errs, err)
		}
	}

	if len(errs) > 0 {
		return errs[0]
	}

	return nil
}

// ReadAllEvents reads all events from the events file (for debugging/testing)
func ReadAllEvents() ([]Event, error) {
	eventsPath := config.GetEventsPath()

	file, err := os.Open(eventsPath)
	if err != nil {
		if os.IsNotExist(err) {
			return []Event{}, nil
		}
		return nil, err
	}
	defer func() { _ = file.Close() }()

	var events []Event
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}

		var event Event
		if err := json.Unmarshal([]byte(line), &event); err != nil {
			continue
		}
		events = append(events, event)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return events, nil
}
