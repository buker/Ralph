package tui

import (
	"context"
	"time"

	"github.com/buker/ralph/internal/hooks"
	"github.com/buker/ralph/internal/prd"
	"github.com/buker/ralph/internal/runner"
	"github.com/buker/ralph/internal/state"
	"github.com/buker/ralph/internal/usage"
	tea "github.com/charmbracelet/bubbletea"
)

const (
	maxOutputLines   = 15
	maxParsedMessages = 50
	minWidthForSplit  = 100
)

// Model represents the TUI state
type Model struct {
	// Run state
	State        *state.State
	TotalIters   int
	CurrentIter  int
	StartTime    time.Time
	Paused       bool
	PendingPause bool // Set when pause requested but waiting for Claude to finish
	Quitting     bool
	ErrorMessage string

	// Options
	NoPauseOnLimit bool // Don't pause when hitting usage limits

	// Current task info
	CurrentTask    *prd.Task
	TasksCompleted int
	TasksTotal     int

	// Output buffer (circular buffer of last N lines)
	OutputLines []string
	LogFile     string

	// Parsed messages for right panel (human-readable Claude output)
	ParsedMessages []ParsedMessage

	// Usage tracking
	UsageTracker *usage.Tracker
	Usage        *usage.UsageData
	LimitWarning bool // Show limit overlay

	// Context/token tracking (current iteration)
	CurrentInputTokens  int64
	CurrentOutputTokens int64
	CurrentCacheTokens  int64
	TotalInputTokens    int64 // Across all iterations this run
	TotalOutputTokens   int64

	// Track current iteration run time
	LastRunStart time.Time

	// Runner
	runner     *runner.Runner
	outputChan chan runner.OutputLine
	ctx        context.Context
	cancel     context.CancelFunc

	// Hooks watcher
	hooksWatcher *hooks.Watcher
	CurrentTool  string        // Currently executing tool (from hooks)
	LastToolTime time.Time     // When the current tool started
	RecentEvents []hooks.Event // Recent hook events for display

	// Window size
	Width  int
	Height int
}

// Options configures the TUI model behavior
type Options struct {
	NoPauseOnLimit bool // Don't pause when hitting usage limits
}

// NewModel creates a new TUI model
func NewModel(totalIterations int, resumeState *state.State, opts *Options) Model {
	ctx, cancel := context.WithCancel(context.Background())

	m := Model{
		TotalIters:     totalIterations,
		CurrentIter:    0,
		StartTime:      time.Now(),
		OutputLines:    make([]string, 0, maxOutputLines),
		ParsedMessages: make([]ParsedMessage, 0, maxParsedMessages),
		UsageTracker:   usage.NewTracker(),
		ctx:            ctx,
		cancel:         cancel,
		outputChan:     make(chan runner.OutputLine, 100),
	}

	// Apply options
	if opts != nil {
		m.NoPauseOnLimit = opts.NoPauseOnLimit
	}

	// If resuming, restore state
	if resumeState != nil {
		m.CurrentIter = resumeState.CurrentIteration
		m.TotalIters = resumeState.TotalIterations
		m.StartTime = resumeState.StartedAt
		m.LogFile = resumeState.LogFile
		m.State = resumeState
	} else {
		// Create new state
		m.State = state.NewState(totalIterations, "")
	}

	// Load initial usage data
	if usageData, err := m.UsageTracker.GetUsage(); err == nil {
		m.Usage = usageData
	}

	// Load initial PRD counts
	m.updatePRDCounts()

	return m
}

// Messages

// TickMsg is sent periodically to update elapsed time
type TickMsg time.Time

// OutputMsg carries Claude output lines
type OutputMsg runner.OutputLine

// IterationCompleteMsg signals an iteration finished
type IterationCompleteMsg struct {
	Err error
}

// TaskFoundMsg carries the current task info
type TaskFoundMsg struct {
	Task *prd.Task
}

// RunnerStartedMsg signals the runner has started
type RunnerStartedMsg struct {
	LogFile string
}

// ErrorMsg carries error information
type ErrorMsg struct {
	Err error
}

// HookEventMsg carries a hook event from Claude
type HookEventMsg struct {
	Event hooks.Event
}

// HooksSetupMsg signals hooks have been set up
type HooksSetupMsg struct {
	Err     error
	Watcher *hooks.Watcher
}

// LimitReachedMsg signals the usage limit has been reached
type LimitReachedMsg struct{}

// UsageUpdatedMsg carries updated usage data
type UsageUpdatedMsg struct {
	Usage *usage.UsageData
}

// Init implements tea.Model
func (m Model) Init() tea.Cmd {
	return tea.Batch(
		tickCmd(),
		m.setupHooks(),
	)
}

// setupHooks sets up Claude hooks and starts the event watcher
func (m *Model) setupHooks() tea.Cmd {
	return func() tea.Msg {
		// Clear events from previous run
		if err := hooks.ClearEvents(); err != nil {
			return HooksSetupMsg{Err: err}
		}

		// Generate .claude/settings.json
		if err := hooks.Setup(); err != nil {
			return HooksSetupMsg{Err: err}
		}

		// Create and start the watcher
		watcher, err := hooks.NewWatcher()
		if err != nil {
			return HooksSetupMsg{Err: err}
		}

		if err := watcher.Start(); err != nil {
			return HooksSetupMsg{Err: err}
		}

		// Return watcher in message - must be set in Update handler
		return HooksSetupMsg{Err: nil, Watcher: watcher}
	}
}

// waitForHookEvent creates a command that waits for hook events
func (m Model) waitForHookEvent() tea.Cmd {
	if m.hooksWatcher == nil {
		return nil
	}

	return func() tea.Msg {
		select {
		case event, ok := <-m.hooksWatcher.Events():
			if !ok {
				return nil
			}
			return HookEventMsg{Event: event}
		case <-m.ctx.Done():
			return nil
		}
	}
}

// Commands

func tickCmd() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return TickMsg(t)
	})
}

// refreshUsageCmd creates a command that refreshes usage data
func (m Model) refreshUsageCmd() tea.Cmd {
	return func() tea.Msg {
		if m.UsageTracker == nil {
			return nil
		}
		usageData, err := m.UsageTracker.GetUsage()
		if err != nil {
			return nil
		}
		return UsageUpdatedMsg{Usage: usageData}
	}
}

// startIterationWithoutIncrement begins a new iteration (increment must be done synchronously before calling)
func (m *Model) startIterationWithoutIncrement() tea.Cmd {
	return func() tea.Msg {
		// NOTE: Iteration increment is done synchronously in Update handlers
		// to ensure BubbleTea sees the updated value

		// Try to load PRD and find current task
		if prd.Exists() {
			prdData, err := prd.Load()
			if err == nil {
				// Update task counts
				m.TasksCompleted = prdData.CountCompleted()
				m.TasksTotal = prdData.CountTotal()

				task := prdData.GetNextTask()
				if task != nil {
					m.State.SetCurrentTask(task.ID, task.Category, task.Description)
					_ = m.State.Save()
					return TaskFoundMsg{Task: task}
				}
			}
		}

		// Save state and start runner
		_ = m.State.Save()
		return m.runClaude()
	}
}

// runClaude starts the Claude CLI
func (m *Model) runClaude() tea.Msg {
	r, err := runner.NewRunner()
	if err != nil {
		return ErrorMsg{Err: err}
	}

	m.runner = r
	m.LogFile = r.GetLogFile()
	m.State.LogFile = m.LogFile
	_ = m.State.Save()

	// Run in goroutine
	go func() {
		err := r.Run(m.ctx, m.outputChan)
		// Signal completion
		m.outputChan <- runner.OutputLine{
			Line:      "__ITERATION_COMPLETE__",
			Timestamp: time.Now(),
		}
		if err != nil {
			m.outputChan <- runner.OutputLine{
				Line:      err.Error(),
				IsError:   true,
				Timestamp: time.Now(),
			}
		}
	}()

	return RunnerStartedMsg{LogFile: r.GetLogFile()}
}

// waitForOutput creates a command that waits for output
func (m Model) waitForOutput() tea.Cmd {
	return func() tea.Msg {
		select {
		case line, ok := <-m.outputChan:
			if !ok {
				return nil
			}
			if line.Line == "__ITERATION_COMPLETE__" {
				return IterationCompleteMsg{}
			}
			return OutputMsg(line)
		case <-m.ctx.Done():
			return nil
		}
	}
}

// addOutputLine adds a line to the output buffer
func (m *Model) addOutputLine(line string) {
	if len(m.OutputLines) >= maxOutputLines {
		m.OutputLines = m.OutputLines[1:]
	}
	m.OutputLines = append(m.OutputLines, line)
}

// addParsedMessage adds a parsed message to the buffer
func (m *Model) addParsedMessage(text string) {
	if text == "" {
		return
	}
	if len(m.ParsedMessages) >= maxParsedMessages {
		m.ParsedMessages = m.ParsedMessages[1:]
	}
	m.ParsedMessages = append(m.ParsedMessages, ParsedMessage{
		Text:      text,
		Timestamp: time.Now(),
	})
}

// updatePRDCounts updates the task completed/total counts from PRD
func (m *Model) updatePRDCounts() {
	if prd.Exists() {
		if prdData, err := prd.Load(); err == nil {
			m.TasksCompleted = prdData.CountCompleted()
			m.TasksTotal = prdData.CountTotal()
		}
	}
}

// addRecentEvent adds a hook event to the recent events buffer
func (m *Model) addRecentEvent(event hooks.Event) {
	const maxRecentEvents = 10
	if len(m.RecentEvents) >= maxRecentEvents {
		m.RecentEvents = m.RecentEvents[1:]
	}
	m.RecentEvents = append(m.RecentEvents, event)
}

// cleanup performs cleanup on quit
func (m *Model) cleanup() {
	if m.cancel != nil {
		m.cancel()
	}
	if m.runner != nil {
		m.runner.Stop()
		_ = m.runner.Close()
	}
	// Stop hooks watcher
	if m.hooksWatcher != nil {
		_ = m.hooksWatcher.Stop()
	}
	// Save final state
	if m.State != nil {
		if m.Quitting {
			m.State.Status = state.StatusPaused
		}
		_ = m.State.Save()
	}
}
