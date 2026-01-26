package config

import (
	_ "embed"
	"os"
	"strings"
)

//go:embed default_prompt.md
var defaultPrompt string

//go:embed generate_prompt.md
var generatePrompt string

// replaceCommandPlaceholders replaces command placeholders in the prompt with configured values.
func replaceCommandPlaceholders(prompt string) string {
	replacer := strings.NewReplacer(
		"{{testCommand}}", GetTestCommand(),
		"{{lintCommand}}", GetLintCommand(),
		"{{buildCommand}}", GetBuildCommand(),
	)
	return replacer.Replace(prompt)
}

// GetPrompt resolves the prompt content using the following priority:
// 1. Path from ralph.yaml (if file exists)
// 2. ./PROMPT.MD (if exists)
// 3. Embedded default prompt
func GetPrompt() (string, error) {
	var promptContent string

	// Priority 1: Try configured path from ralph.yaml
	configuredPath := GetPromptPath()
	if configuredPath != "" && configuredPath != defaultPromptPath {
		content, err := os.ReadFile(configuredPath)
		if err == nil {
			promptContent = string(content)
			return replaceCommandPlaceholders(promptContent), nil
		}
		// If configured path doesn't exist, fall through to defaults
	}

	// Priority 2: Try default PROMPT.MD in current directory
	content, err := os.ReadFile(defaultPromptPath)
	if err == nil {
		promptContent = string(content)
		return replaceCommandPlaceholders(promptContent), nil
	}

	// Priority 3: Return embedded default prompt
	return replaceCommandPlaceholders(defaultPrompt), nil
}

// GetDefaultPrompt returns the embedded default prompt.
func GetDefaultPrompt() string {
	return defaultPrompt
}

// PromptFileExists checks if a prompt file exists at the configured or default path.
func PromptFileExists() bool {
	// Check configured path
	configuredPath := GetPromptPath()
	if _, err := os.Stat(configuredPath); err == nil {
		return true
	}

	// Check default path
	if _, err := os.Stat(defaultPromptPath); err == nil {
		return true
	}

	return false
}

// GetPromptSource returns which source the prompt is coming from.
// Returns "config", "default_file", or "embedded".
func GetPromptSource() string {
	configuredPath := GetPromptPath()

	// Check if configured path exists and is different from default
	if configuredPath != "" && configuredPath != defaultPromptPath {
		if _, err := os.Stat(configuredPath); err == nil {
			return "config"
		}
	}

	// Check if default PROMPT.MD exists
	if _, err := os.Stat(defaultPromptPath); err == nil {
		return "default_file"
	}

	return "embedded"
}

// GetGeneratePrompt returns the generate prompt with the plan file path substituted.
func GetGeneratePrompt(planFilePath string) string {
	return strings.ReplaceAll(generatePrompt, "{{planFile}}", planFilePath)
}
