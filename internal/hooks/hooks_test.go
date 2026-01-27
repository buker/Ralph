package hooks

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestIsRalphHook(t *testing.T) {
	tests := []struct {
		command string
		want    bool
	}{
		{"# ralph-event-hook; echo 'test'", true},
		{"echo 'not a ralph hook'", false},
		{"/opt/homebrew/bin/something", false},
		{"# ralph-event-hook; echo '{\"event\":\"Stop\"}'", true},
	}

	for _, tt := range tests {
		got := isRalphHook(tt.command)
		if got != tt.want {
			t.Errorf("isRalphHook(%q) = %v, want %v", tt.command, got, tt.want)
		}
	}
}

func TestFilterOutRalphHooks(t *testing.T) {
	rules := []interface{}{
		map[string]interface{}{
			"hooks": []interface{}{
				map[string]interface{}{
					"type":    "command",
					"command": "echo 'keep this'",
				},
			},
		},
		map[string]interface{}{
			"hooks": []interface{}{
				map[string]interface{}{
					"type":    "command",
					"command": "# ralph-event-hook; echo 'remove this'",
				},
			},
		},
	}

	filtered := filterOutRalphHooks(rules)
	if len(filtered) != 1 {
		t.Errorf("Expected 1 rule after filtering, got %d", len(filtered))
	}
}

func TestRemoveSettings(t *testing.T) {
	// Create a temp home directory for testing
	tmpHome, err := os.MkdirTemp("", "ralph-test-home")
	if err != nil {
		t.Fatalf("Failed to create temp home: %v", err)
	}
	defer func() { _ = os.RemoveAll(tmpHome) }()

	// Override home directory for the test
	origHome := os.Getenv("HOME")
	_ = os.Setenv("HOME", tmpHome)
	defer func() { _ = os.Setenv("HOME", origHome) }()

	// Create a mock settings.json with Ralph hooks
	claudeDir := filepath.Join(tmpHome, ".claude")
	if err := os.MkdirAll(claudeDir, 0755); err != nil {
		t.Fatalf("Failed to create .claude dir: %v", err)
	}

	existingSettings := Settings{
		"permissions": map[string]interface{}{
			"allow": []string{},
		},
		"hooks": map[string]interface{}{
			"Stop": []interface{}{
				map[string]interface{}{
					"hooks": []interface{}{
						map[string]interface{}{
							"type":    "command",
							"command": "echo 'keep this'",
						},
					},
				},
				map[string]interface{}{
					"hooks": []interface{}{
						map[string]interface{}{
							"type":    "command",
							"command": "# ralph-event-hook; echo 'remove this'",
						},
					},
				},
			},
		},
	}

	data, _ := json.MarshalIndent(existingSettings, "", "  ")
	settingsPath := filepath.Join(claudeDir, "settings.json")
	if err := os.WriteFile(settingsPath, data, 0644); err != nil {
		t.Fatalf("Failed to write existing settings: %v", err)
	}

	// Run RemoveSettings
	if err := RemoveSettings(); err != nil {
		t.Fatalf("RemoveSettings failed: %v", err)
	}

	// Verify Ralph hooks were removed
	updatedData, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatalf("Failed to read updated settings: %v", err)
	}

	var updatedSettings Settings
	if err := json.Unmarshal(updatedData, &updatedSettings); err != nil {
		t.Fatalf("Failed to parse updated settings: %v", err)
	}

	hooksSection, ok := updatedSettings["hooks"].(map[string]interface{})
	if !ok {
		t.Fatal("Expected hooks section in settings")
	}

	stopRules, ok := hooksSection["Stop"].([]interface{})
	if !ok {
		t.Fatal("Expected Stop hook rules")
	}

	if len(stopRules) != 1 {
		t.Errorf("Expected 1 Stop rule after RemoveSettings, got %d", len(stopRules))
	}
}
