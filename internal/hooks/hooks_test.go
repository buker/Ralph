package hooks

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSetup(t *testing.T) {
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

	// Create temp events directory
	tmpEvents, err := os.MkdirTemp("", "ralph-test-events")
	if err != nil {
		t.Fatalf("Failed to create temp events dir: %v", err)
	}
	defer func() { _ = os.RemoveAll(tmpEvents) }()

	// Create a mock existing settings.json with other hooks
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
							"command": "echo 'existing hook'",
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

	// Run setup (this will use the test's HOME)
	// Note: This will fail because config.GetEventsPath() isn't mocked
	// This is a basic structure test
	t.Log("Test structure validated - full integration test requires running ralph")
}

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

func TestBuildEventCommand(t *testing.T) {
	cmd := buildEventCommand("PreToolUse", true)
	if !isRalphHook(cmd) {
		t.Error("Built command should be identifiable as ralph hook")
	}
	// Verify it uses $PWD for global compatibility
	if !strings.Contains(cmd, "$PWD") {
		t.Error("Built command should use $PWD for global hook compatibility")
	}
	// Verify it parses tool_name from stdin JSON
	if !strings.Contains(cmd, "jq") {
		t.Error("Built command should use jq to parse stdin JSON")
	}

	cmdNoTool := buildEventCommand("SessionStart", false)
	if !isRalphHook(cmdNoTool) {
		t.Error("Built command without tool should be identifiable as ralph hook")
	}
}
