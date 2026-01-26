package config

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/viper"
)

const (
	// Default values
	defaultPromptPath = "PROMPT.MD"
	defaultPRDPath      = "prd.json"
	defaultStatePath    = "ralph-state.json"
	defaultLogsPath     = ".ralph/logs/"
	defaultEventsPath   = ".ralph/events.jsonl"
	defaultCommand      = "claude --dangerously-skip-permissions --verbose -p {{prompt}} --output-format stream-json"
	defaultTestCommand  = "make test"
	defaultLintCommand  = "make lint"
	defaultBuildCommand = "make build"
)

// Init initializes the configuration system.
// Should be called once at application startup.
func Init() error {
	// Set defaults first
	viper.SetDefault("paths.prompt", defaultPromptPath)
	viper.SetDefault("paths.prd", defaultPRDPath)
	viper.SetDefault("paths.state", defaultStatePath)
	viper.SetDefault("paths.logs", defaultLogsPath)
	viper.SetDefault("paths.events", defaultEventsPath)
	viper.SetDefault("command", defaultCommand)
	viper.SetDefault("commands.test", defaultTestCommand)
	viper.SetDefault("commands.lint", defaultLintCommand)
	viper.SetDefault("commands.build", defaultBuildCommand)

	// Look for ralph.yaml explicitly in current directory
	configFile := "ralph.yaml"
	if _, err := os.Stat(configFile); err == nil {
		viper.SetConfigFile(configFile)
		if err := viper.ReadInConfig(); err != nil {
			return err
		}
	}
	// If config file doesn't exist, use defaults (no error)

	return nil
}

// GetPromptPath returns the configured prompt file path.
func GetPromptPath() string {
	return viper.GetString("paths.prompt")
}

// GetPRDPath returns the configured PRD file path.
func GetPRDPath() string {
	return viper.GetString("paths.prd")
}

// GetStatePath returns the configured state file path.
func GetStatePath() string {
	return viper.GetString("paths.state")
}

// GetLogsPath returns the configured logs directory path.
func GetLogsPath() string {
	return viper.GetString("paths.logs")
}

// GetEventsPath returns the configured events file path.
func GetEventsPath() string {
	return viper.GetString("paths.events")
}

// GetCommand returns the configured Claude command template.
func GetCommand() string {
	return viper.GetString("command")
}

// GetTestCommand returns the configured test command.
func GetTestCommand() string {
	return viper.GetString("commands.test")
}

// GetLintCommand returns the configured lint command.
func GetLintCommand() string {
	return viper.GetString("commands.lint")
}

// GetBuildCommand returns the configured build command.
func GetBuildCommand() string {
	return viper.GetString("commands.build")
}


// GetEventsDir returns the directory containing the events file.
func GetEventsDir() string {
	return filepath.Dir(GetEventsPath())
}

// BuildCommand builds the actual command by replacing {{prompt}} placeholder.
// The prompt is kept as a single argument to preserve multi-line content.
func BuildCommand(prompt string) []string {
	cmdTemplate := GetCommand()
	// Split the template first, before replacing the prompt
	parts := strings.Fields(cmdTemplate)

	// Find and replace {{prompt}} placeholder, keeping it as a single argument
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		if part == "{{prompt}}" {
			result = append(result, prompt)
		} else if strings.Contains(part, "{{prompt}}") {
			// Handle case where {{prompt}} is part of a larger string
			result = append(result, strings.Replace(part, "{{prompt}}", prompt, 1))
		} else {
			result = append(result, part)
		}
	}
	return result
}

// EnsureDirectories creates necessary directories if they don't exist.
func EnsureDirectories() error {
	dirs := []string{
		GetLogsPath(),
		GetEventsDir(),
	}

	for _, dir := range dirs {
		if dir != "" && dir != "." {
			if err := os.MkdirAll(dir, 0755); err != nil {
				return err
			}
		}
	}

	return nil
}

// ConfigFileUsed returns the config file path if one was loaded.
func ConfigFileUsed() string {
	return viper.ConfigFileUsed()
}

// IsConfigLoaded returns true if a config file was loaded.
func IsConfigLoaded() bool {
	return viper.ConfigFileUsed() != ""
}
