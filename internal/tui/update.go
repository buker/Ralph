package tui

import (
	"time"

	"github.com/buker/ralph/internal/hooks"
	"github.com/buker/ralph/internal/state"
	tea "github.com/charmbracelet/bubbletea"
)

// Update handles messages and updates the model
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return m.handleKeyPress(msg)

	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height
		return m, nil

	case TickMsg:
		// Refresh usage data every 10 seconds
		cmds := []tea.Cmd{tickCmd()}
		if time.Now().Second()%10 == 0 {
			cmds = append(cmds, m.refreshUsageCmd())
		}
		return m, tea.Batch(cmds...)

	case OutputMsg:
		if !msg.IsError || msg.Line != "" {
			m.addOutputLine(msg.Line)
			// Try to parse human-readable text from Claude's stream-json output
			if text, ok := ParseClaudeOutput(msg.Line); ok && text != "" {
				m.addParsedMessage(text)
			}
			// Try to parse tool use from log output (this is where tool names come from)
			if toolName, ok := IsToolUseMessage(msg.Line); ok && toolName != "" {
				m.CurrentTool = toolName
				m.LastToolTime = msg.Timestamp
				// Create a synthetic event for the UI since hooks don't have tool names
				event := hooks.Event{
					Timestamp: msg.Timestamp,
					Type:      hooks.EventPreToolUse,
					Tool:      toolName,
				}
				m.addRecentEvent(event)
			}
			// Try to parse usage/token info
			if usage, ok := ParseUsageInfo(msg.Line); ok {
				m.CurrentInputTokens = usage.InputTokens
				m.CurrentOutputTokens = usage.OutputTokens
				m.CurrentCacheTokens = usage.CacheCreationInputTokens + usage.CacheReadInputTokens
			}
		}
		return m, m.waitForOutput()

	case RunnerStartedMsg:
		m.LogFile = msg.LogFile
		m.LastRunStart = time.Now()
		return m, tea.Batch(m.waitForOutput(), m.refreshUsageCmd())

	case TaskFoundMsg:
		m.CurrentTask = msg.Task
		return m, func() tea.Msg {
			return m.runClaude()
		}

	case IterationCompleteMsg:
		return m.handleIterationComplete(msg)

	case ErrorMsg:
		m.ErrorMessage = msg.Err.Error()
		m.State.Status = state.StatusFailed
		_ = m.State.Save()
		return m, nil

	case HooksSetupMsg:
		if msg.Err != nil {
			// Non-fatal: continue without hooks
			m.addOutputLine("[hooks] Setup failed: " + msg.Err.Error())
			m.addParsedMessage("[Hooks] Setup failed: " + msg.Err.Error())
		} else {
			// Store the watcher on the model
			m.hooksWatcher = msg.Watcher
			m.addParsedMessage("[Hooks] Ready - watching for Claude tool events")
		}
		// Only increment for first iteration if this is a fresh start (not resuming)
		// When resuming, CurrentIter is already set to the iteration we were on
		if m.CurrentIter == 0 {
			m.CurrentIter++
			m.State.CurrentIteration = m.CurrentIter
			_ = m.State.Save()
		}

		// Hooks set up successfully, start iteration and hook event listener
		if msg.Err != nil {
			return m, m.startIterationWithoutIncrement()
		}
		return m, tea.Batch(
			m.startIterationWithoutIncrement(),
			m.waitForHookEvent(),
		)

	case HookEventMsg:
		m.handleHookEvent(msg.Event)
		// Hook events are shown in the Events panel, no need to duplicate in Claude Messages
		return m, m.waitForHookEvent()

	case UsageUpdatedMsg:
		m.Usage = msg.Usage
		// Check if limit reached
		if msg.Usage != nil && msg.Usage.LimitReached && !m.LimitWarning {
			return m, func() tea.Msg {
				return LimitReachedMsg{}
			}
		}
		return m, nil

	case LimitReachedMsg:
		m.LimitWarning = true
		if m.NoPauseOnLimit {
			// Just show warning but continue working
			m.addOutputLine("[usage] 5-hour rolling limit reached - continuing (no-pause mode)")
			return m, nil
		}
		m.Paused = true
		m.State.Status = state.StatusPaused
		_ = m.State.Save()
		if m.runner != nil {
			m.runner.Stop()
		}
		m.addOutputLine("[usage] 5-hour rolling limit reached - work paused")
		return m, nil
	}

	return m, nil
}

// handleHookEvent processes a hook event from Claude
func (m *Model) handleHookEvent(event hooks.Event) {
	switch event.Type {
	case hooks.EventSessionStart:
		m.addRecentEvent(event)
		m.addOutputLine("[hooks] Session started")
	case hooks.EventPreToolUse:
		// Skip PreToolUse from hooks - we get tool names from log output instead
		// The hooks don't have tool names, so we rely on log parsing
	case hooks.EventPostToolUse:
		// Add PostToolUse event with the current tool name (from log parsing)
		event.Tool = m.CurrentTool
		event.Success = true // Assume success if we got here
		m.addRecentEvent(event)
		m.CurrentTool = ""
	case hooks.EventStop:
		m.addRecentEvent(event)
		m.addOutputLine("[hooks] Claude stopped")
	}
}

// handleKeyPress processes keyboard input
func (m Model) handleKeyPress(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		m.Quitting = true
		m.cleanup()
		return m, tea.Quit

	case "p":
		if !m.Paused && !m.PendingPause {
			// Set pending pause - will pause after current iteration completes
			m.PendingPause = true
			m.addParsedMessage("[Ralph] Pausing after current iteration completes...")
		}
		return m, nil

	case "r":
		// Cancel pending pause if one is set
		if m.PendingPause {
			m.PendingPause = false
			m.addParsedMessage("[Ralph] Pause cancelled - continuing...")
			return m, nil
		}
		if m.Paused {
			// Check if runner is already running (shouldn't happen, but safety check)
			if m.runner != nil && m.runner.IsRunning() {
				m.addParsedMessage("[Ralph] Claude is already running")
				return m, nil
			}
			m.Paused = false
			m.State.Status = state.StatusRunning
			_ = m.State.Save()
			// Resume the same iteration - no increment needed
			return m, m.startIterationWithoutIncrement()
		}
		return m, nil
	}

	return m, nil
}

// handleIterationComplete processes the end of an iteration
func (m Model) handleIterationComplete(_ IterationCompleteMsg) (tea.Model, tea.Cmd) {
	// Accumulate token totals
	m.TotalInputTokens += m.CurrentInputTokens
	m.TotalOutputTokens += m.CurrentOutputTokens
	m.CurrentInputTokens = 0
	m.CurrentOutputTokens = 0
	m.CurrentCacheTokens = 0

	// Mark current task as completed
	m.State.CompleteCurrentTask()
	m.CurrentTask = nil

	// Refresh PRD task counts (Claude may have marked tasks as passes: true)
	m.updatePRDCounts()

	// Close current runner
	if m.runner != nil {
		_ = m.runner.Close()
	}

	// Check if pending pause was requested
	if m.PendingPause {
		m.PendingPause = false
		m.Paused = true
		m.State.Status = state.StatusPaused
		_ = m.State.Save()
		m.addParsedMessage("[Ralph] Paused - press 'r' to resume")
		return m, nil
	}

	// Check if we're done
	if m.CurrentIter >= m.TotalIters {
		m.State.Status = state.StatusCompleted
		_ = m.State.Save()
		// Clean up and exit after a short delay
		m.cleanup()
		return m, tea.Sequence(
			tea.Tick(2*time.Second, func(t time.Time) tea.Msg {
				return tea.Quit()
			}),
		)
	}

	// INCREMENT HERE (synchronously, before returning) for next iteration
	m.CurrentIter++
	m.State.CurrentIteration = m.CurrentIter
	_ = m.State.Save()

	// Sleep between iterations
	return m, tea.Sequence(
		tea.Tick(10*time.Second, func(t time.Time) tea.Msg {
			return nil
		}),
		m.startIterationWithoutIncrement(),
	)
}
