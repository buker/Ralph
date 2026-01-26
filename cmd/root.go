package cmd

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/buker/ralph/internal/config"
	"github.com/buker/ralph/internal/state"
	"github.com/buker/ralph/internal/tui"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"
)

var (
	noPauseOnLimit bool
)

var rootCmd = &cobra.Command{
	Use:     "ralph",
	Short:   "Ralph Loop Monitor - A TUI for running Claude iterations",
	Version: FullVersion(),
	Long: `Ralph Loop Monitor is a terminal user interface (TUI) that manages
iterative Claude CLI executions with progress tracking, crash recovery,
and real-time output streaming.

Version: ` + FullVersion(),
}

var runCmd = &cobra.Command{
	Use:   "run <iterations>",
	Short: "Start a new run with the specified number of iterations",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		iterations, err := strconv.Atoi(args[0])
		if err != nil || iterations < 1 {
			fmt.Println("Error: iterations must be a positive integer")
			os.Exit(1)
		}

		// Check for incomplete run
		hasIncomplete, prevState, err := state.HasIncompleteRun()
		if err != nil {
			fmt.Printf("Error checking state: %v\n", err)
			os.Exit(1)
		}

		if hasIncomplete {
			fmt.Printf("Found incomplete run at iteration %d/%d.\n",
				prevState.CurrentIteration, prevState.TotalIterations)
			fmt.Print("Would you like to resume? (y/n): ")

			var response string
			_, _ = fmt.Scanln(&response)

			if response == "y" || response == "Y" {
				runTUI(prevState.TotalIterations, prevState)
				return
			}

			// Delete old state if not resuming
			_ = state.Delete()
		}

		runTUI(iterations, nil)
	},
}

var resumeCmd = &cobra.Command{
	Use:   "resume",
	Short: "Resume from a previous incomplete run",
	Run: func(cmd *cobra.Command, args []string) {
		hasIncomplete, prevState, err := state.HasIncompleteRun()
		if err != nil {
			fmt.Printf("Error checking state: %v\n", err)
			os.Exit(1)
		}

		if !hasIncomplete {
			fmt.Println("No incomplete run found to resume.")
			os.Exit(1)
		}

		fmt.Printf("Resuming from iteration %d/%d...\n",
			prevState.CurrentIteration, prevState.TotalIterations)

		runTUI(prevState.TotalIterations, prevState)
	},
}

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show current state without starting the TUI",
	Run: func(cmd *cobra.Command, args []string) {
		// Show config info
		fmt.Println("Configuration:")
		fmt.Println("--------------")
		if config.IsConfigLoaded() {
			fmt.Printf("Config File:      %s\n", config.ConfigFileUsed())
		} else {
			fmt.Println("Config File:      (using defaults)")
		}
		fmt.Printf("PRD Path:         %s\n", config.GetPRDPath())
		fmt.Printf("State Path:       %s\n", config.GetStatePath())
		fmt.Printf("Logs Path:        %s\n", config.GetLogsPath())
		fmt.Printf("Prompt Source:    %s\n", config.GetPromptSource())
		fmt.Println()

		st, err := state.Load()
		if err != nil {
			fmt.Printf("Error loading state: %v\n", err)
			os.Exit(1)
		}

		if st == nil {
			fmt.Println("No state file found. No run in progress.")
			return
		}

		fmt.Println("Ralph State:")
		fmt.Println("------------")
		fmt.Printf("Status:           %s\n", st.Status)
		fmt.Printf("Progress:         %d/%d iterations\n", st.CurrentIteration, st.TotalIterations)
		fmt.Printf("Started:          %s\n", st.StartedAt.Format("2006-01-02 15:04:05"))
		fmt.Printf("Last Updated:     %s\n", st.LastUpdated.Format("2006-01-02 15:04:05"))
		fmt.Printf("Log File:         %s\n", st.LogFile)

		if st.CurrentTask != nil {
			fmt.Println("\nCurrent Task:")
			fmt.Printf("  ID:          %s\n", st.CurrentTask.ID)
			fmt.Printf("  Category:    %s\n", st.CurrentTask.Category)
			fmt.Printf("  Description: %s\n", st.CurrentTask.Description)
		}

		if len(st.CompletedTasks) > 0 {
			fmt.Printf("\nCompleted Tasks: %d\n", len(st.CompletedTasks))
			for _, t := range st.CompletedTasks {
				fmt.Printf("  - %s\n", t)
			}
		}
	},
}

var cleanCmd = &cobra.Command{
	Use:   "clean",
	Short: "Remove the state file",
	Run: func(cmd *cobra.Command, args []string) {
		if err := state.Delete(); err != nil {
			fmt.Printf("Error deleting state: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("State file removed.")
	},
}

func runTUI(iterations int, resumeState *state.State) {
	opts := &tui.Options{
		NoPauseOnLimit: noPauseOnLimit,
	}
	model := tui.NewModel(iterations, resumeState, opts)

	p := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error running TUI: %v\n", err)
		os.Exit(1)
	}

	// Print completion summary after TUI exits
	printCompletionSummary()
}

func printCompletionSummary() {
	st, err := state.Load()
	if err != nil {
		fmt.Printf("Error loading final state: %v\n", err)
		return
	}

	if st == nil {
		return
	}

	fmt.Println()
	fmt.Println("═══════════════════════════════════════════")
	fmt.Println("              Ralph Run Complete           ")
	fmt.Println("═══════════════════════════════════════════")
	fmt.Println()

	// Status with color indicator
	statusIcon := "✓"
	statusText := "Completed"
	switch st.Status {
	case state.StatusCompleted:
		statusIcon = "✓"
		statusText = "Completed"
	case state.StatusFailed:
		statusIcon = "✗"
		statusText = "Failed"
	case state.StatusPaused:
		statusIcon = "⏸"
		statusText = "Paused"
	case state.StatusRunning:
		statusIcon = "○"
		statusText = "Interrupted"
	}

	fmt.Printf("  Status:      %s %s\n", statusIcon, statusText)
	fmt.Printf("  Iterations:  %d/%d\n", st.CurrentIteration, st.TotalIterations)

	// Calculate duration
	duration := st.LastUpdated.Sub(st.StartedAt)
	fmt.Printf("  Duration:    %s\n", formatDuration(duration))

	if st.LogFile != "" {
		fmt.Printf("  Log file:    %s\n", st.LogFile)
	}

	if len(st.CompletedTasks) > 0 {
		fmt.Printf("  Tasks done:  %d\n", len(st.CompletedTasks))
	}

	fmt.Println()
	fmt.Println("═══════════════════════════════════════════")
	fmt.Println()
}

func formatDuration(d time.Duration) string {
	hours := int(d.Hours())
	minutes := int(d.Minutes()) % 60
	seconds := int(d.Seconds()) % 60

	if hours > 0 {
		return fmt.Sprintf("%dh %dm %ds", hours, minutes, seconds)
	}
	if minutes > 0 {
		return fmt.Sprintf("%dm %ds", minutes, seconds)
	}
	return fmt.Sprintf("%ds", seconds)
}

func init() {
	cobra.OnInitialize(initConfig)

	// Add flags to run and resume commands
	runCmd.Flags().BoolVar(&noPauseOnLimit, "no-pause-on-limit", false, "Don't pause when hitting 5-hour or weekly usage limits")
	resumeCmd.Flags().BoolVar(&noPauseOnLimit, "no-pause-on-limit", false, "Don't pause when hitting 5-hour or weekly usage limits")

	rootCmd.AddCommand(runCmd)
	rootCmd.AddCommand(resumeCmd)
	rootCmd.AddCommand(statusCmd)
	rootCmd.AddCommand(cleanCmd)
}

// initConfig initializes the configuration system
func initConfig() {
	if err := config.Init(); err != nil {
		fmt.Printf("Warning: failed to load config: %v\n", err)
	}
}

// Execute runs the root command
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
