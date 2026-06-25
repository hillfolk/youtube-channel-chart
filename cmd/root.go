package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "go-cli-app-template",
	Short: "A CLI application template with a Bubble Tea progress TUI",
	Long: `go-cli-app-template is a starting point for new Go CLI applications.

It ships with a 'run' subcommand that demonstrates a multi-step progress
TUI built on charmbracelet/bubbletea, with an automatic plain-output
fallback when stdout is not a terminal.`,
	// Runtime failures from RunE shouldn't dump the usage block; cobra still
	// prints usage for genuine flag/argument parsing errors.
	SilenceUsage: true,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
