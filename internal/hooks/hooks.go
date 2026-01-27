package hooks

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	claudeSettingsFile = "settings.json"
	// ralphHookMarker is used to identify Ralph-managed hooks in the settings
	ralphHookMarker = "ralph-event-hook"
)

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
