package usage

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"
)

// Pricing constants (per million tokens)
const (
	InputPricePerMillion         = 3.0   // $3/M input tokens
	OutputPricePerMillion        = 15.0  // $15/M output tokens
	CacheCreationPricePerMillion = 3.75  // $3.75/M cache creation tokens

	// Rolling window durations
	FiveHourWindowDuration = 5 * time.Hour
	WeeklyWindowDuration   = 7 * 24 * time.Hour

	// Minimum samples needed for P90 calculation
	MinSamplesForP90 = 5

	// Default fallback limits (used when not enough history for P90)
	DefaultTokenLimit   = 19000
	DefaultCostLimit    = 18.0
	DefaultMessageLimit = 755
)

// UsageEntry represents a single usage entry from Claude's JSONL files
type UsageEntry struct {
	Type      string    `json:"type"`
	Timestamp time.Time `json:"timestamp"`
	Message   *Message  `json:"message,omitempty"`
}

// Message contains the usage data
type Message struct {
	Usage *TokenUsage `json:"usage,omitempty"`
}

// TokenUsage contains token counts
type TokenUsage struct {
	InputTokens              int64 `json:"input_tokens"`
	OutputTokens             int64 `json:"output_tokens"`
	CacheCreationInputTokens int64 `json:"cache_creation_input_tokens"`
	CacheReadInputTokens     int64 `json:"cache_read_input_tokens"`
}

// UsageData contains aggregated usage information
type UsageData struct {
	// Current 5h rolling window
	FiveHourTokens      int64
	FiveHourTokenLimit  int64
	FiveHourCost        float64
	FiveHourCostLimit   float64
	FiveHourMessages    int
	FiveHourMsgLimit    int
	FiveHourPercentUsed float64       // Percentage of 5h limit used (based on cost)
	FiveHourResetIn     time.Duration // Time until oldest entry expires

	// Weekly rolling window
	WeeklyTokens      int64
	WeeklyCost        float64
	WeeklyMessages    int
	WeeklyPercentUsed float64       // Percentage of weekly limit used
	WeeklyResetIn     time.Duration // Time until oldest weekly entry expires

	// Current session (this Ralph run)
	SessionStart time.Time
	SessionCost  float64

	// Limits
	LimitReached bool // true if any limit reached
}

// SessionData represents a single session's usage for P90 calculation
type SessionData struct {
	Tokens   int64
	Cost     float64
	Messages int
}

// Tracker tracks Claude usage across sessions
type Tracker struct {
	sessionStart time.Time
	claudeDir    string
}

// NewTracker creates a new usage tracker
func NewTracker() *Tracker {
	homeDir, _ := os.UserHomeDir()
	return &Tracker{
		sessionStart: time.Now(),
		claudeDir:    filepath.Join(homeDir, ".claude", "projects"),
	}
}

// GetUsage loads and calculates current usage data with P90-based limits
func (t *Tracker) GetUsage() (*UsageData, error) {
	entries, err := t.loadAllEntries()
	if err != nil {
		return nil, err
	}

	now := time.Now()
	fiveHourStart := now.Add(-FiveHourWindowDuration)
	weeklyStart := now.Add(-WeeklyWindowDuration)
	historyStart := now.Add(-8 * 24 * time.Hour) // 8 days for P90 calculation

	data := &UsageData{
		SessionStart: t.sessionStart,
	}

	var oldestInFiveHour time.Time
	var oldestInWeekly time.Time

	// For P90 calculation: group entries into sessions (5h gaps = new session)
	var historicalSessions []SessionData
	var currentSessionData SessionData
	var lastEntryTime time.Time

	for _, entry := range entries {
		if entry.Message == nil || entry.Message.Usage == nil {
			continue
		}

		usage := entry.Message.Usage
		cost := CalculateCost(usage)
		tokens := usage.InputTokens + usage.OutputTokens + usage.CacheCreationInputTokens

		// Check if in 5-hour rolling window
		if entry.Timestamp.After(fiveHourStart) {
			data.FiveHourCost += cost
			data.FiveHourTokens += tokens
			data.FiveHourMessages++

			if oldestInFiveHour.IsZero() || entry.Timestamp.Before(oldestInFiveHour) {
				oldestInFiveHour = entry.Timestamp
			}
		}

		// Check if in weekly rolling window
		if entry.Timestamp.After(weeklyStart) {
			data.WeeklyCost += cost
			data.WeeklyTokens += tokens
			data.WeeklyMessages++

			if oldestInWeekly.IsZero() || entry.Timestamp.Before(oldestInWeekly) {
				oldestInWeekly = entry.Timestamp
			}
		}

		// Check if in current Ralph session
		if entry.Timestamp.After(t.sessionStart) {
			data.SessionCost += cost
		}

		// Build historical sessions for P90 (entries in last 8 days)
		if entry.Timestamp.After(historyStart) {
			// New session if gap > 5 hours
			if !lastEntryTime.IsZero() && entry.Timestamp.Sub(lastEntryTime) > FiveHourWindowDuration {
				if currentSessionData.Tokens > 0 {
					historicalSessions = append(historicalSessions, currentSessionData)
				}
				currentSessionData = SessionData{}
			}
			currentSessionData.Tokens += tokens
			currentSessionData.Cost += cost
			currentSessionData.Messages++
			lastEntryTime = entry.Timestamp
		}
	}

	// Save last session
	if currentSessionData.Tokens > 0 {
		historicalSessions = append(historicalSessions, currentSessionData)
	}

	// Calculate P90-based limits
	data.FiveHourTokenLimit, data.FiveHourCostLimit, data.FiveHourMsgLimit = calculateP90Limits(historicalSessions)

	// Calculate time until oldest entry expires
	if !oldestInFiveHour.IsZero() {
		expiryTime := oldestInFiveHour.Add(FiveHourWindowDuration)
		if expiryTime.After(now) {
			data.FiveHourResetIn = expiryTime.Sub(now)
		}
	}

	if !oldestInWeekly.IsZero() {
		expiryTime := oldestInWeekly.Add(WeeklyWindowDuration)
		if expiryTime.After(now) {
			data.WeeklyResetIn = expiryTime.Sub(now)
		}
	}

	// Calculate percentage used (based on cost)
	if data.FiveHourCostLimit > 0 {
		data.FiveHourPercentUsed = (data.FiveHourCost / data.FiveHourCostLimit) * 100
	}

	// Weekly percentage: estimate based on 5h limit * 33.6 (168h/5h sessions per week)
	weeklyLimit := data.FiveHourCostLimit * 33.6
	if weeklyLimit > 0 {
		data.WeeklyPercentUsed = (data.WeeklyCost / weeklyLimit) * 100
	}

	// Don't use internal limit detection - let Claude run until actual API rate limit
	// The P90-based estimation doesn't match Anthropic's actual limits
	data.LimitReached = false

	return data, nil
}

// calculateP90Limits calculates P90-based limits from historical sessions
func calculateP90Limits(sessions []SessionData) (tokenLimit int64, costLimit float64, msgLimit int) {
	if len(sessions) < MinSamplesForP90 {
		// Not enough data, use defaults
		return DefaultTokenLimit, DefaultCostLimit, DefaultMessageLimit
	}

	// Sort sessions by each metric and get P90
	tokens := make([]int64, len(sessions))
	costs := make([]float64, len(sessions))
	msgs := make([]int, len(sessions))

	for i, s := range sessions {
		tokens[i] = s.Tokens
		costs[i] = s.Cost
		msgs[i] = s.Messages
	}

	slices.Sort(tokens)
	slices.Sort(costs)
	slices.Sort(msgs)

	p90Index := int(float64(len(sessions)) * 0.9)
	if p90Index >= len(sessions) {
		p90Index = len(sessions) - 1
	}

	tokenLimit = max(tokens[p90Index], DefaultTokenLimit)
	costLimit = max(costs[p90Index]*1.2, DefaultCostLimit) // 20% buffer
	msgLimit = max(msgs[p90Index], DefaultMessageLimit)

	return tokenLimit, costLimit, msgLimit
}


// CalculateCost calculates the cost for a given token usage
func CalculateCost(usage *TokenUsage) float64 {
	if usage == nil {
		return 0
	}

	inputCost := float64(usage.InputTokens) / 1_000_000 * InputPricePerMillion
	outputCost := float64(usage.OutputTokens) / 1_000_000 * OutputPricePerMillion
	cacheCost := float64(usage.CacheCreationInputTokens) / 1_000_000 * CacheCreationPricePerMillion

	return inputCost + outputCost + cacheCost
}

// loadAllEntries loads all usage entries from Claude's project files
func (t *Tracker) loadAllEntries() ([]UsageEntry, error) {
	var entries []UsageEntry

	// Find all JSONL files in ~/.claude/projects/
	err := filepath.Walk(t.claudeDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // Skip inaccessible paths
		}
		if !info.IsDir() && filepath.Ext(path) == ".jsonl" {
			fileEntries, err := t.loadEntriesFromFile(path)
			if err == nil {
				entries = append(entries, fileEntries...)
			}
		}
		return nil
	})

	if err != nil && !os.IsNotExist(err) {
		return entries, err
	}

	return entries, nil
}

// loadEntriesFromFile loads usage entries from a single JSONL file
func (t *Tracker) loadEntriesFromFile(path string) ([]UsageEntry, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()

	var entries []UsageEntry
	scanner := bufio.NewScanner(file)
	// Increase buffer size for large lines
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, 1024*1024)

	for scanner.Scan() {
		var entry UsageEntry
		if err := json.Unmarshal(scanner.Bytes(), &entry); err != nil {
			continue // Skip malformed lines
		}
		// Only include entries with usage data
		if entry.Message != nil && entry.Message.Usage != nil {
			entries = append(entries, entry)
		}
	}

	return entries, scanner.Err()
}

// FormatCost formats a cost value as a dollar amount
func FormatCost(cost float64) string {
	if cost < 0.01 {
		return "$0.00"
	}
	return fmt.Sprintf("$%.2f", cost)
}

// FormatDuration formats a duration in a human-readable way
func FormatDuration(d time.Duration) string {
	if d < 0 {
		return "0m"
	}

	hours := int(d.Hours())
	minutes := int(d.Minutes()) % 60

	if hours > 0 {
		return fmt.Sprintf("%dh %dm", hours, minutes)
	}
	return fmt.Sprintf("%dm", minutes)
}
