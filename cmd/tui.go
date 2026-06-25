package cmd

import (
	"context"
	"errors"
	"os"
	"os/signal"
	"syscall"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/mattn/go-isatty"
	"github.com/spf13/cobra"

	"github.com/OWNER/go-cli-app-template/internal/tui"
)

var tuiCmd = &cobra.Command{
	Use:   "tui",
	Short: "Launch an interactive task-list TUI (Bubble Tea sample)",
	Long: `Launch a small interactive to-do program built on charmbracelet/bubbletea.

It demonstrates the interactive side of Bubble Tea — a keyboard-driven
Model-Update-View loop — to complement the non-interactive progress TUI shown
by the 'run' command.

Keys: ↑/↓ (or j/k) move · space toggle · a add · d delete · q quit.

The command needs an interactive terminal; it errors out when stdout is not a
TTY (for example in CI or when piped).`,
	Args: cobra.NoArgs,
	RunE: tuiE,
}

func init() {
	rootCmd.AddCommand(tuiCmd)
}

func tuiE(cmd *cobra.Command, _ []string) error {
	if !isatty.IsTerminal(os.Stdout.Fd()) {
		return errors.New("the tui command requires an interactive terminal")
	}

	ctx, cancel := signal.NotifyContext(cmd.Context(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	p := tea.NewProgram(tui.NewModel(), tea.WithAltScreen(), tea.WithContext(ctx))
	if _, err := p.Run(); err != nil && !errors.Is(err, context.Canceled) {
		return err
	}
	return nil
}
