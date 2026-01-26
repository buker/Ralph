package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/buker/ralph/internal/state"
	"github.com/buker/ralph/internal/usage"
	"github.com/charmbracelet/lipgloss"
)

// Styles
var (
	// Header styles
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("99"))

	headerStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241"))

	headerValueStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("86"))

	// Panel styles
	leftPanelStyle = lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("62")).
			Padding(0, 1)

	rightPanelStyle = lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("62")).
			Padding(0, 1)

	panelTitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("99")).
			MarginBottom(1)

	// Task box style
	taskBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("62")).
			Padding(0, 1).
			MarginTop(1).
			MarginBottom(1)

	// Status styles
	statusRunningStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("42")).
				Bold(true)

	statusPausedStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("214")).
				Bold(true)

	statusCompletedStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("34")).
				Bold(true)

	statusFailedStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("196")).
				Bold(true)

	progressBarStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("99"))

	labelStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241"))

	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241"))

	errorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("196")).
			Bold(true)

	// Message styles for right panel
	messageTimeStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("241")).
				Bold(true)

	messageTextStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("252"))

	// Limit warning styles
	limitWarningBoxStyle = lipgloss.NewStyle().
				Border(lipgloss.DoubleBorder()).
				BorderForeground(lipgloss.Color("196")).
				Padding(1, 2).
				Align(lipgloss.Center)

	limitWarningTitleStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("196"))

	// Token meter styles
	tokenMeterLowStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("42")) // Green

	tokenMeterMedStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("214")) // Yellow/Orange

	tokenMeterHighStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("196")) // Red

	// Hook event styles
	hookEventToolStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("86")).
				Bold(true)

	hookEventTimeStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("241"))

	hookEventSuccessStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("42"))

	hookEventFailStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("196"))
)

// View renders the TUI
func (m Model) View() string {
	if m.Quitting {
		return "\n  Saving state and exiting...\n\n"
	}

	// If limit warning is active, show overlay
	if m.LimitWarning && m.Usage != nil {
		return m.renderLimitWarning()
	}

	var b strings.Builder

	// Render header with usage stats
	b.WriteString(m.renderHeader())
	b.WriteString("\n")

	// Use split layout when terminal is wide enough (>= 100 chars)
	if m.Width >= minWidthForSplit {
		b.WriteString(m.renderSplitLayout())
	} else {
		b.WriteString(m.renderSingleColumn())
	}

	// Error message if any
	if m.ErrorMessage != "" {
		b.WriteString(errorStyle.Render(fmt.Sprintf("Error: %s", m.ErrorMessage)))
		b.WriteString("\n\n")
	}

	// Help footer
	b.WriteString(m.renderHelp())

	return b.String()
}

// renderHeader renders the title and usage statistics
func (m Model) renderHeader() string {
	var b strings.Builder

	// Title
	b.WriteString(titleStyle.Render("  RALPH LOOP MONITOR"))
	b.WriteString("\n")

	// Usage stats line
	usageParts := []string{}

	// PRD task progress
	if m.TasksTotal > 0 {
		taskProgress := fmt.Sprintf("%d/%d", m.TasksCompleted, m.TasksTotal)
		usageParts = append(usageParts, fmt.Sprintf("Tasks: %s", headerValueStyle.Render(taskProgress)))
	}

	if m.Usage != nil {
		// Run cost
		sessionCost := usage.FormatCost(m.Usage.SessionCost)
		usageParts = append(usageParts, fmt.Sprintf("Run: %s", headerValueStyle.Render(sessionCost)))

		// 5h % used
		fiveHourPct := fmt.Sprintf("%.0f%%", m.Usage.FiveHourPercentUsed)
		usageParts = append(usageParts, fmt.Sprintf("5h: %s", headerValueStyle.Render(fiveHourPct)))

		// Week % used
		weeklyPct := fmt.Sprintf("%.0f%%", m.Usage.WeeklyPercentUsed)
		usageParts = append(usageParts, fmt.Sprintf("Week: %s", headerValueStyle.Render(weeklyPct)))

		// 5h reset in
		if m.Usage.FiveHourResetIn > 0 {
			resetStr := usage.FormatDuration(m.Usage.FiveHourResetIn)
			usageParts = append(usageParts, fmt.Sprintf("5h Reset: %s", headerValueStyle.Render(resetStr)))
		}

		// Week reset in
		if m.Usage.WeeklyResetIn > 0 {
			resetStr := formatDurationDays(m.Usage.WeeklyResetIn)
			usageParts = append(usageParts, fmt.Sprintf("Week Reset: %s", headerValueStyle.Render(resetStr)))
		}
	} else {
		usageParts = append(usageParts, "Usage: loading...")
	}

	b.WriteString(headerStyle.Render("  " + strings.Join(usageParts, " | ")))
	b.WriteString("\n")

	// Context/Token line
	tokenParts := []string{}

	// Current iteration tokens
	if m.CurrentInputTokens > 0 || m.CurrentOutputTokens > 0 {
		currentTokens := formatTokens(m.CurrentInputTokens + m.CurrentOutputTokens)
		tokenParts = append(tokenParts, fmt.Sprintf("Current: %s", headerValueStyle.Render(currentTokens)))

		// Show input/output breakdown
		inTokens := formatTokens(m.CurrentInputTokens)
		outTokens := formatTokens(m.CurrentOutputTokens)
		tokenParts = append(tokenParts, fmt.Sprintf("In: %s Out: %s", headerValueStyle.Render(inTokens), headerValueStyle.Render(outTokens)))
	}

	// Cache tokens if present
	if m.CurrentCacheTokens > 0 {
		cacheTokens := formatTokens(m.CurrentCacheTokens)
		tokenParts = append(tokenParts, fmt.Sprintf("Cache: %s", headerValueStyle.Render(cacheTokens)))
	}

	// Total tokens across all iterations
	totalTokens := m.TotalInputTokens + m.TotalOutputTokens + m.CurrentInputTokens + m.CurrentOutputTokens
	if totalTokens > 0 {
		tokenParts = append(tokenParts, fmt.Sprintf("Total: %s", headerValueStyle.Render(formatTokens(totalTokens))))
	}

	if len(tokenParts) > 0 {
		b.WriteString(headerStyle.Render("  " + strings.Join(tokenParts, " | ")))
		b.WriteString("\n")
	}

	return b.String()
}

// formatTokens formats token count with K/M suffix
func formatTokens(tokens int64) string {
	if tokens >= 1_000_000 {
		return fmt.Sprintf("%.1fM", float64(tokens)/1_000_000)
	}
	if tokens >= 1_000 {
		return fmt.Sprintf("%.1fK", float64(tokens)/1_000)
	}
	return fmt.Sprintf("%d", tokens)
}

// renderSplitLayout renders the two-panel layout
func (m Model) renderSplitLayout() string {
	// Calculate widths - true 50/50 split
	totalWidth := m.Width - 4 // Account for margins
	halfWidth := (totalWidth - 3) / 2 // -3 for gap between panels

	// Ensure minimum width
	minWidth := 40
	leftWidth := max(halfWidth, minWidth)
	rightWidth := max(halfWidth, minWidth)

	// Calculate panel heights
	panelHeight := m.Height - 8 // Account for header, footer, margins
	if panelHeight < 10 {
		panelHeight = 10
	}

	// Render panels with explicit width and height constraints
	leftContent := m.renderLeftPanel(leftWidth - 4)
	rightContent := m.renderRightPanel(rightWidth - 4)

	leftPanel := leftPanelStyle.
		Width(leftWidth).
		MaxWidth(leftWidth).
		Height(panelHeight).
		MaxHeight(panelHeight).
		Render(leftContent)

	rightPanel := rightPanelStyle.
		Width(rightWidth).
		MaxWidth(rightWidth).
		Height(panelHeight).
		MaxHeight(panelHeight).
		Render(rightContent)

	return lipgloss.JoinHorizontal(lipgloss.Top, leftPanel, " ", rightPanel) + "\n"
}

// renderSingleColumn renders fallback single-column layout for narrow terminals
func (m Model) renderSingleColumn() string {
	var b strings.Builder

	// Progress bar
	b.WriteString(m.renderProgress())
	b.WriteString("\n\n")

	// Current task
	b.WriteString(m.renderCurrentTask())
	b.WriteString("\n")

	// Status and elapsed
	b.WriteString(m.renderStatus())
	b.WriteString("\n\n")

	// Claude Messages (human-readable, not raw JSON)
	b.WriteString(m.renderMessagesCompact())
	b.WriteString("\n")

	// Log file path
	if m.LogFile != "" {
		b.WriteString(labelStyle.Render(fmt.Sprintf("  Log: %s", m.LogFile)))
		b.WriteString("\n")
	}

	return b.String()
}

// renderMessagesCompact renders Claude messages for single-column layout
func (m Model) renderMessagesCompact() string {
	var b strings.Builder

	b.WriteString(labelStyle.Render("  Claude Messages:"))
	b.WriteString("\n")

	if len(m.ParsedMessages) == 0 {
		b.WriteString(labelStyle.Render("  (waiting for output...)"))
		return b.String()
	}

	// Show last 10 messages in compact format
	messages := m.ParsedMessages
	showCount := min(10, len(messages))
	messages = messages[len(messages)-showCount:]

	// Display newest first
	for i := len(messages) - 1; i >= 0; i-- {
		msg := messages[i]
		timestamp := msg.Timestamp.Format("15:04:05")
		b.WriteString(messageTimeStyle.Render(timestamp))
		b.WriteString("\n")

		// Truncate long messages for compact view
		text := msg.Text
		if len(text) > 200 {
			text = text[:197] + "..."
		}
		// Wrap to ~55 chars for narrow terminals
		text = wrapText(text, 55)
		lines := strings.Split(text, "\n")
		for _, line := range lines {
			if line != "" {
				b.WriteString(messageTextStyle.Render(line))
				b.WriteString("\n")
			}
		}
		b.WriteString("\n")
	}

	return b.String()
}

// renderLeftPanel renders the left panel content (progress, task, status, tokens, hooks)
func (m Model) renderLeftPanel(width int) string {
	var b strings.Builder

	// Top half: Progress, task, status
	b.WriteString(m.renderProgress())
	b.WriteString("\n\n")

	b.WriteString(m.renderCurrentTaskCompact(width))
	b.WriteString("\n")

	b.WriteString(m.renderStatus())
	b.WriteString("\n\n")

	// Bottom half: Token meter and hook events
	b.WriteString(m.renderTokenMeter(width))
	b.WriteString("\n\n")

	b.WriteString(m.renderHookEvents(width))

	return b.String()
}

// Context limits for different models (in tokens)
const (
	ContextLimit200K = 200000 // Claude 3.5 Sonnet, Opus 4, etc.
	ContextLimit100K = 100000 // Older models
)

// renderTokenMeter renders a visual context/token usage meter
func (m Model) renderTokenMeter(width int) string {
	var b strings.Builder

	b.WriteString(panelTitleStyle.Render("Context"))
	b.WriteString("\n")

	// Calculate total tokens in current context
	// Context includes input tokens + cache tokens (cache read represents context served from cache)
	currentTokens := m.CurrentInputTokens + m.CurrentCacheTokens
	contextLimit := int64(ContextLimit200K) // Assume 200K context

	// Calculate percentage
	var percentage float64
	if contextLimit > 0 {
		percentage = float64(currentTokens) / float64(contextLimit) * 100
	}

	// Build the meter bar
	meterWidth := width - 15 // Leave room for percentage text
	if meterWidth < 10 {
		meterWidth = 10
	}

	filled := int(percentage * float64(meterWidth) / 100)
	if filled > meterWidth {
		filled = meterWidth
	}

	// Choose color based on usage level
	var meterStyle lipgloss.Style
	switch {
	case percentage >= 80:
		meterStyle = tokenMeterHighStyle
	case percentage >= 50:
		meterStyle = tokenMeterMedStyle
	default:
		meterStyle = tokenMeterLowStyle
	}

	bar := strings.Repeat("█", filled) + strings.Repeat("░", meterWidth-filled)
	pctText := fmt.Sprintf("%5.1f%%", percentage)

	b.WriteString(meterStyle.Render(bar))
	b.WriteString(" ")
	b.WriteString(labelStyle.Render(pctText))
	b.WriteString("\n\n")

	// Token details
	b.WriteString(labelStyle.Render("Input:  "))
	b.WriteString(headerValueStyle.Render(formatTokens(m.CurrentInputTokens)))
	b.WriteString("\n")

	b.WriteString(labelStyle.Render("Output: "))
	b.WriteString(headerValueStyle.Render(formatTokens(m.CurrentOutputTokens)))
	b.WriteString("\n")

	if m.CurrentCacheTokens > 0 {
		b.WriteString(labelStyle.Render("Cache:  "))
		b.WriteString(headerValueStyle.Render(formatTokens(m.CurrentCacheTokens)))
		b.WriteString("\n")
	}

	// Total across all iterations
	totalTokens := m.TotalInputTokens + m.TotalOutputTokens
	if totalTokens > 0 {
		b.WriteString("\n")
		b.WriteString(labelStyle.Render("Session Total: "))
		b.WriteString(headerValueStyle.Render(formatTokens(totalTokens + m.CurrentInputTokens + m.CurrentOutputTokens)))
	}

	return b.String()
}

// renderLogs renders recent raw log output
func (m Model) renderLogs(width int) string {
	var b strings.Builder

	b.WriteString(panelTitleStyle.Render("Logs"))
	b.WriteString("\n")

	// Show log file path
	if m.LogFile != "" {
		b.WriteString(labelStyle.Render(fmt.Sprintf("File: %s", m.LogFile)))
		b.WriteString("\n")
	}

	if len(m.OutputLines) == 0 {
		b.WriteString(labelStyle.Render("(no output yet)"))
		return b.String()
	}

	// Show last 5 lines of output
	lines := m.OutputLines
	showCount := min(5, len(lines))
	startIdx := len(lines) - showCount

	for i := startIdx; i < len(lines); i++ {
		line := lines[i]
		// Truncate long lines
		if len(line) > width-2 {
			line = line[:width-5] + "..."
		}
		b.WriteString(labelStyle.Render(line))
		b.WriteString("\n")
	}

	return b.String()
}

// renderHookEvents renders recent Claude hook events
func (m Model) renderHookEvents(width int) string {
	var b strings.Builder

	b.WriteString(panelTitleStyle.Render("Hook Events"))
	b.WriteString("\n")

	if len(m.RecentEvents) == 0 {
		b.WriteString(labelStyle.Render("(no events yet)"))
		return b.String()
	}

	// Show last 8 events (newest first)
	events := m.RecentEvents
	showCount := min(8, len(events))
	startIdx := len(events) - showCount

	for i := len(events) - 1; i >= startIdx; i-- {
		event := events[i]
		timestamp := event.Timestamp.Format("15:04:05")

		// Format based on event type
		var eventLine string
		switch event.Type {
		case "SessionStart":
			eventLine = fmt.Sprintf("%s %s",
				hookEventTimeStyle.Render(timestamp),
				statusRunningStyle.Render("Session Started"),
			)
		case "PreToolUse":
			toolName := event.Tool
			if toolName == "" {
				toolName = "unknown"
			}
			// Truncate long tool names
			if len(toolName) > width-20 {
				toolName = toolName[:width-23] + "..."
			}
			eventLine = fmt.Sprintf("%s %s %s",
				hookEventTimeStyle.Render(timestamp),
				labelStyle.Render("→"),
				hookEventToolStyle.Render(toolName),
			)
		case "PostToolUse":
			toolName := event.Tool
			if toolName == "" {
				toolName = "unknown"
			}
			// Truncate long tool names
			if len(toolName) > width-25 {
				toolName = toolName[:width-28] + "..."
			}
			// Show success/fail status
			var statusStr string
			if event.Success {
				statusStr = hookEventSuccessStyle.Render("✓")
			} else {
				statusStr = hookEventFailStyle.Render("✗")
			}
			// Show duration if available
			durationStr := ""
			if event.DurationMs > 0 {
				durationStr = fmt.Sprintf(" %dms", event.DurationMs)
			}
			eventLine = fmt.Sprintf("%s %s %s %s%s",
				hookEventTimeStyle.Render(timestamp),
				labelStyle.Render("←"),
				hookEventToolStyle.Render(toolName),
				statusStr,
				labelStyle.Render(durationStr),
			)
		case "Stop":
			eventLine = fmt.Sprintf("%s %s",
				hookEventTimeStyle.Render(timestamp),
				statusCompletedStyle.Render("Session Stopped"),
			)
		default:
			eventLine = fmt.Sprintf("%s %s",
				hookEventTimeStyle.Render(timestamp),
				labelStyle.Render(string(event.Type)),
			)
		}

		b.WriteString(eventLine)
		b.WriteString("\n")
	}

	return b.String()
}

// renderRightPanel renders the right panel content (Claude messages)
func (m Model) renderRightPanel(width int) string {
	var b strings.Builder

	b.WriteString(panelTitleStyle.Render("Claude Messages"))
	b.WriteString("\n")

	if len(m.ParsedMessages) == 0 {
		b.WriteString(labelStyle.Render("(waiting for output...)"))
		return b.String()
	}

	// Calculate available height (leave room for title)
	availableLines := 15
	if m.Height > 0 {
		availableLines = (m.Height - 12) / 2 // Rough estimate
		availableLines = max(availableLines, 5)
		availableLines = min(availableLines, 20)
	}

	// Get recent messages that fit
	messages := m.ParsedMessages
	if len(messages) > availableLines {
		messages = messages[len(messages)-availableLines:]
	}

	// Display newest messages first (reverse order)
	for i := len(messages) - 1; i >= 0; i-- {
		msg := messages[i]
		timestamp := msg.Timestamp.Format("15:04:05")
		b.WriteString(messageTimeStyle.Render(timestamp))
		b.WriteString("\n")

		// Wrap text to panel width
		text := wrapText(msg.Text, width-2)
		lines := strings.Split(text, "\n")
		for _, line := range lines {
			if line != "" {
				b.WriteString(messageTextStyle.Render(line))
				b.WriteString("\n")
			}
		}
		b.WriteString("\n")
	}

	return b.String()
}

// renderProgress renders the progress bar
func (m Model) renderProgress() string {
	total := m.TotalIters
	current := min(m.CurrentIter, total)

	width := 20
	filled := 0
	if total > 0 {
		filled = (current * width) / total
	}
	filled = min(filled, width)

	bar := strings.Repeat("#", filled) + strings.Repeat("-", width-filled)

	return fmt.Sprintf("Progress: [%s] %d/%d",
		progressBarStyle.Render(bar),
		current,
		total,
	)
}

// renderCurrentTask renders the current task box
func (m Model) renderCurrentTask() string {
	var content string

	if m.CurrentTask != nil {
		content = fmt.Sprintf("%s %s\n%s %s\n%s %s",
			labelStyle.Render("ID:"),
			m.CurrentTask.ID,
			labelStyle.Render("Category:"),
			m.CurrentTask.Category,
			labelStyle.Render("Description:"),
			m.CurrentTask.Description,
		)
	} else {
		content = labelStyle.Render("No task currently active")
	}

	return "  Current Task:\n" + taskBoxStyle.Render(content)
}

// renderCurrentTaskCompact renders a compact version for the split layout
func (m Model) renderCurrentTaskCompact(width int) string {
	var b strings.Builder

	b.WriteString("Current Task:\n")

	if m.CurrentTask != nil {
		content := fmt.Sprintf("%s %s\n%s %s\n%s %s",
			labelStyle.Render("ID:"),
			truncate(m.CurrentTask.ID, width-10),
			labelStyle.Render("Cat:"),
			truncate(m.CurrentTask.Category, width-10),
			labelStyle.Render("Desc:"),
			truncate(m.CurrentTask.Description, width-10),
		)
		b.WriteString(taskBoxStyle.Width(width - 2).Render(content))
	} else {
		b.WriteString(taskBoxStyle.Width(width - 2).Render(labelStyle.Render("No task active")))
	}

	return b.String()
}

// renderStatus renders status and elapsed time
func (m Model) renderStatus() string {
	var statusStr string
	switch {
	case m.State != nil && m.State.Status == state.StatusCompleted:
		statusStr = statusCompletedStyle.Render("# Completed")
	case m.State != nil && m.State.Status == state.StatusFailed:
		statusStr = statusFailedStyle.Render("# Failed")
	case m.Paused:
		statusStr = statusPausedStyle.Render("# Paused")
	case m.PendingPause:
		statusStr = statusPausedStyle.Render("# Pausing...")
	default:
		statusStr = statusRunningStyle.Render("# Running")
	}

	elapsed := time.Since(m.StartTime)
	elapsedStr := formatDuration(elapsed)

	// Current tool (from hooks)
	toolStr := ""
	if m.CurrentTool != "" {
		toolStr = fmt.Sprintf("\nTool: %s", statusRunningStyle.Render(m.CurrentTool))
	}

	return fmt.Sprintf("Status: %s\nElapsed: %s%s",
		statusStr,
		elapsedStr,
		toolStr,
	)
}

// renderHelp renders the help footer (just keybindings, no separator)
func (m Model) renderHelp() string {
	return helpStyle.Render("  [q] quit  [p] pause  [r] resume")
}

// renderLimitWarning renders the limit reached overlay
func (m Model) renderLimitWarning() string {
	var content strings.Builder

	content.WriteString(limitWarningTitleStyle.Render("USAGE LIMIT REACHED"))
	content.WriteString("\n\n")
	content.WriteString("You've reached a usage limit.\n")
	content.WriteString("Work has been paused.\n\n")

	if m.Usage != nil {
		if m.Usage.FiveHourResetIn > 0 {
			resetStr := usage.FormatDuration(m.Usage.FiveHourResetIn)
			content.WriteString(fmt.Sprintf("5h reset in: %s\n", headerValueStyle.Render(resetStr)))
		}
		if m.Usage.WeeklyResetIn > 0 {
			resetStr := formatDurationDays(m.Usage.WeeklyResetIn)
			content.WriteString(fmt.Sprintf("Week reset in: %s\n", headerValueStyle.Render(resetStr)))
		}
		content.WriteString("\n")
	}

	content.WriteString("[q] to quit")

	box := limitWarningBoxStyle.Render(content.String())

	// Center the box
	if m.Width > 0 && m.Height > 0 {
		return lipgloss.Place(m.Width, m.Height, lipgloss.Center, lipgloss.Center, box)
	}

	return "\n\n" + box + "\n\n"
}

// Helper functions

// formatDuration formats a duration as "Xm Ys"
func formatDuration(d time.Duration) string {
	d = d.Round(time.Second)
	h := d / time.Hour
	d -= h * time.Hour
	m := d / time.Minute
	d -= m * time.Minute
	s := d / time.Second

	if h > 0 {
		return fmt.Sprintf("%dh %dm %ds", h, m, s)
	}
	if m > 0 {
		return fmt.Sprintf("%dm %ds", m, s)
	}
	return fmt.Sprintf("%ds", s)
}

// formatDurationDays formats a duration including days
func formatDurationDays(d time.Duration) string {
	if d < 0 {
		return "0m"
	}

	days := int(d.Hours()) / 24
	hours := int(d.Hours()) % 24
	minutes := int(d.Minutes()) % 60

	if days > 0 {
		return fmt.Sprintf("%dd %dh", days, hours)
	}
	if hours > 0 {
		return fmt.Sprintf("%dh %dm", hours, minutes)
	}
	return fmt.Sprintf("%dm", minutes)
}

// truncate truncates a string to the given length
func truncate(s string, maxLen int) string {
	if maxLen < 4 {
		maxLen = 4
	}
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}

// wrapText wraps text to the given width
func wrapText(text string, width int) string {
	if width < 10 {
		width = 10
	}

	var result strings.Builder
	lines := strings.Split(text, "\n")

	for i, line := range lines {
		if i > 0 {
			result.WriteString("\n")
		}

		// Skip empty lines
		if strings.TrimSpace(line) == "" {
			continue
		}

		// Wrap long lines
		for len(line) > width {
			// Find a good break point
			breakPoint := width
			for breakPoint > width/2 {
				if line[breakPoint] == ' ' {
					break
				}
				breakPoint--
			}
			if breakPoint <= width/2 {
				breakPoint = width
			}

			result.WriteString(strings.TrimSpace(line[:breakPoint]))
			result.WriteString("\n")
			line = strings.TrimSpace(line[breakPoint:])
		}
		if len(line) > 0 {
			result.WriteString(line)
		}
	}

	return result.String()
}
