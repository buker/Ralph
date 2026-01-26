package hooks

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/buker/ralph/internal/config"
)

const (
	claudeSettingsFile = "settings.json"
	// ralphHookMarker is used to identify Ralph-managed hooks in the settings
	ralphHookMarker = "ralph-event-hook"
)

// Hook represents a single hook configuration
type Hook struct {
	Type    string `json:"type"`
	Command string `json:"command"`
}

// HookRule represents a hook rule with optional matcher
type HookRule struct {
	Matcher string `json:"matcher,omitempty"`
	Hooks   []Hook `json:"hooks"`
}

// Settings represents the ~/.claude/settings.json structure
// Using map for flexibility to preserve unknown fields
type Settings map[string]interface{}

// getGlobalSettingsPath returns the path to ~/.claude/settings.json
func getGlobalSettingsPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %w", err)
	}
	return filepath.Join(home, ".claude", claudeSettingsFile), nil
}

// loadSettings loads existing settings from ~/.claude/settings.json
func loadSettings(path string) (Settings, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return Settings{}, nil
		}
		return nil, err
	}

	var settings Settings
	if err := json.Unmarshal(data, &settings); err != nil {
		return nil, err
	}
	return settings, nil
}

// saveSettings writes settings to ~/.claude/settings.json
func saveSettings(path string, settings Settings) error {
	// Ensure directory exists
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create settings directory: %w", err)
	}

	data, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

// isRalphHook checks if a hook command is a Ralph-managed hook
func isRalphHook(command string) bool {
	return strings.Contains(command, ralphHookMarker)
}

// filterOutRalphHooks removes Ralph hooks from a hook rule list
func filterOutRalphHooks(rules []interface{}) []interface{} {
	var filtered []interface{}
	for _, rule := range rules {
		ruleMap, ok := rule.(map[string]interface{})
		if !ok {
			filtered = append(filtered, rule)
			continue
		}

		hooks, ok := ruleMap["hooks"].([]interface{})
		if !ok {
			filtered = append(filtered, rule)
			continue
		}

		var nonRalphHooks []interface{}
		for _, hook := range hooks {
			hookMap, ok := hook.(map[string]interface{})
			if !ok {
				nonRalphHooks = append(nonRalphHooks, hook)
				continue
			}
			command, _ := hookMap["command"].(string)
			if !isRalphHook(command) {
				nonRalphHooks = append(nonRalphHooks, hook)
			}
		}

		if len(nonRalphHooks) > 0 {
			newRule := make(map[string]interface{})
			for k, v := range ruleMap {
				newRule[k] = v
			}
			newRule["hooks"] = nonRalphHooks
			filtered = append(filtered, newRule)
		}
	}
	return filtered
}

// Setup merges Ralph hooks into ~/.claude/settings.json while preserving existing hooks
// Hooks use $PWD so they work globally for any project
func Setup() error {
	// Ensure local events directory exists for the current project
	eventsDir := config.GetEventsDir()
	if err := os.MkdirAll(eventsDir, 0755); err != nil {
		return fmt.Errorf("failed to create events directory: %w", err)
	}

	settingsPath, err := getGlobalSettingsPath()
	if err != nil {
		return err
	}

	// Load existing settings
	settings, err := loadSettings(settingsPath)
	if err != nil {
		return fmt.Errorf("failed to load existing settings: %w", err)
	}

	// Get or create hooks section
	hooksSection, ok := settings["hooks"].(map[string]interface{})
	if !ok {
		hooksSection = make(map[string]interface{})
	}

	// Define Ralph's hooks (use $PWD so they work for any project)
	ralphHooks := map[string]HookRule{
		"SessionStart": {
			Hooks: []Hook{{
				Type:    "command",
				Command: buildEventCommand("SessionStart", false),
			}},
		},
		"PreToolUse": {
			Matcher: "Bash|Edit|Write|Read|MultiEdit|Glob|Grep|Task",
			Hooks: []Hook{{
				Type:    "command",
				Command: buildEventCommand("PreToolUse", true),
			}},
		},
		"PostToolUse": {
			Matcher: "Bash|Edit|Write|Read|MultiEdit|Glob|Grep|Task",
			Hooks: []Hook{{
				Type:    "command",
				Command: buildEventCommand("PostToolUse", true),
			}},
		},
		"Stop": {
			Hooks: []Hook{{
				Type:    "command",
				Command: buildEventCommand("Stop", false),
			}},
		},
	}

	// Merge Ralph hooks into each hook type
	for hookType, ralphRule := range ralphHooks {
		existingRules, _ := hooksSection[hookType].([]interface{})

		// Filter out any existing Ralph hooks first
		existingRules = filterOutRalphHooks(existingRules)

		// Convert Ralph rule to map for JSON
		ralphRuleMap := map[string]interface{}{
			"hooks": []interface{}{
				map[string]interface{}{
					"type":    ralphRule.Hooks[0].Type,
					"command": ralphRule.Hooks[0].Command,
				},
			},
		}
		if ralphRule.Matcher != "" {
			ralphRuleMap["matcher"] = ralphRule.Matcher
		}

		// Append Ralph's hook rule
		existingRules = append(existingRules, ralphRuleMap)
		hooksSection[hookType] = existingRules
	}

	settings["hooks"] = hooksSection

	if err := saveSettings(settingsPath, settings); err != nil {
		return fmt.Errorf("failed to save settings: %w", err)
	}

	return nil
}

// buildEventCommand creates a shell command to write an event to the events file
// Uses $PWD so hooks work globally for any project where Claude is running
// Includes ralphHookMarker for identification (as trailing comment)
// Claude Code passes hook data via stdin as JSON, so we parse it with jq
func buildEventCommand(eventType string, includeTool bool) string {
	// Use $PWD so events go to the current project's .ralph directory
	// mkdir -p ensures the directory exists before writing
	eventsPath := `"$PWD/.ralph/events.jsonl"`
	mkdirCmd := `mkdir -p "$PWD/.ralph"`
	// Marker goes at END as trailing comment (not at start, which would comment out the whole line!)
	marker := fmt.Sprintf(" # %s", ralphHookMarker)

	if includeTool {
		// Read tool_name from stdin JSON using jq
		// Claude Code passes: {"tool_name": "...", "tool_input": {...}}
		return fmt.Sprintf(
			`%s && TOOL=$(cat | jq -r '.tool_name // empty') && echo '{"ts":"'$(date -u +%%Y-%%m-%%dT%%H:%%M:%%SZ)'","event":"%s","tool":"'"$TOOL"'"}' >> %s%s`,
			mkdirCmd, eventType, eventsPath, marker,
		)
	}
	return fmt.Sprintf(
		`%s && echo '{"ts":"'$(date -u +%%Y-%%m-%%dT%%H:%%M:%%SZ)'","event":"%s"}' >> %s%s`,
		mkdirCmd, eventType, eventsPath, marker,
	)
}

// ClearEvents truncates the events file for a new run
func ClearEvents() error {
	eventsPath := config.GetEventsPath()

	// Ensure events directory exists
	eventsDir := filepath.Dir(eventsPath)
	if err := os.MkdirAll(eventsDir, 0755); err != nil {
		return fmt.Errorf("failed to create events directory: %w", err)
	}

	// Truncate or create the events file
	f, err := os.Create(eventsPath)
	if err != nil {
		return fmt.Errorf("failed to clear events file: %w", err)
	}
	return f.Close()
}

// GetSettingsPath returns the path to ~/.claude/settings.json
func GetSettingsPath() string {
	path, err := getGlobalSettingsPath()
	if err != nil {
		return ""
	}
	return path
}

// SettingsExist checks if ~/.claude/settings.json exists
func SettingsExist() bool {
	path, err := getGlobalSettingsPath()
	if err != nil {
		return false
	}
	_, err = os.Stat(path)
	return err == nil
}

// RemoveSettings removes only Ralph's hooks from ~/.claude/settings.json
// Preserves all other hooks and settings
func RemoveSettings() error {
	settingsPath, err := getGlobalSettingsPath()
	if err != nil {
		return err
	}

	settings, err := loadSettings(settingsPath)
	if err != nil {
		return err
	}

	hooksSection, ok := settings["hooks"].(map[string]interface{})
	if !ok {
		return nil // No hooks to remove
	}

	// Remove Ralph hooks from each hook type
	hookTypes := []string{"SessionStart", "PreToolUse", "PostToolUse", "Stop"}
	for _, hookType := range hookTypes {
		if rules, ok := hooksSection[hookType].([]interface{}); ok {
			filtered := filterOutRalphHooks(rules)
			if len(filtered) > 0 {
				hooksSection[hookType] = filtered
			} else {
				delete(hooksSection, hookType)
			}
		}
	}

	settings["hooks"] = hooksSection
	return saveSettings(settingsPath, settings)
}
