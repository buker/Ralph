package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/buker/ralph/internal/config"
	"github.com/spf13/cobra"
)

var generateCmd = &cobra.Command{
	Use:   "generate <plan-file>",
	Short: "Generate tasks from a plan file",
	Long: `Generate tasks in prd.json format from a plan file.

This command takes a path to a plan file and generates properly sized,
dependency-aware tasks suitable for iterative development.

Example:
  ralph generate docs/plans/2025-01-21-feature-plan.md`,
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		planFile := args[0]

		// Check if plan file exists
		if _, err := os.Stat(planFile); os.IsNotExist(err) {
			fmt.Printf("Error: plan file does not exist: %s\n", planFile)
			os.Exit(1)
		}

		// Get the generate prompt with plan file path substituted
		prompt := config.GetGeneratePrompt(planFile)

		// Build the claude command
		cmdParts := config.BuildCommand(prompt)

		fmt.Printf("Generating tasks from: %s\n", planFile)
		fmt.Println("Running Claude...")

		// Execute the command
		claudeCmd := exec.Command(cmdParts[0], cmdParts[1:]...)
		claudeCmd.Stdout = os.Stdout
		claudeCmd.Stderr = os.Stderr
		claudeCmd.Stdin = os.Stdin

		if err := claudeCmd.Run(); err != nil {
			// Check if it's an exit error
			if exitErr, ok := err.(*exec.ExitError); ok {
				os.Exit(exitErr.ExitCode())
			}
			fmt.Printf("Error running claude: %v\n", err)
			os.Exit(1)
		}
	},
}

var generateDryRunCmd = &cobra.Command{
	Use:   "dry-run <plan-file>",
	Short: "Show the prompt that would be sent without executing",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		planFile := args[0]

		// Check if plan file exists
		if _, err := os.Stat(planFile); os.IsNotExist(err) {
			fmt.Printf("Error: plan file does not exist: %s\n", planFile)
			os.Exit(1)
		}

		prompt := config.GetGeneratePrompt(planFile)
		cmdParts := config.BuildCommand(prompt)

		fmt.Println("Would execute:")
		fmt.Println(strings.Join(cmdParts, " "))
		fmt.Println()
		fmt.Println("Prompt content:")
		fmt.Println("---------------")
		fmt.Println(prompt)
	},
}

func init() {
	generateCmd.AddCommand(generateDryRunCmd)
	rootCmd.AddCommand(generateCmd)
}
