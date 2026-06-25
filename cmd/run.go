package cmd

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
	"text/tabwriter"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/mattn/go-isatty"
	"github.com/spf13/cobra"

	"github.com/OWNER/go-cli-app-template/app/handler"
	"github.com/OWNER/go-cli-app-template/internal/progress"
)

var (
	noTUI    bool
	listOnly bool
)

var runCmd = &cobra.Command{
	Use:   "run [scenario]",
	Short: "Run a sample scenario with a Bubble Tea progress TUI",
	Long: `Run one of the built-in sample scenarios. By default, an interactive
Bubble Tea TUI is shown when stdout is a terminal; otherwise plain line output
is written to stderr.

With no argument the "` + handler.DefaultScenario + `" scenario runs. Pass a scenario name to
run a different one, or --list to see them all.

Use --no-tui to force plain mode (useful in CI).`,
	Args: cobra.MaximumNArgs(1),
	RunE: runE,
}

func init() {
	runCmd.Flags().BoolVar(&noTUI, "no-tui", false, "force plain output (no TUI)")
	runCmd.Flags().BoolVar(&listOnly, "list", false, "list available scenarios and exit")
	rootCmd.AddCommand(runCmd)
}

func runE(cmd *cobra.Command, args []string) error {
	if listOnly {
		return listScenarios(cmd.OutOrStdout())
	}

	name := handler.DefaultScenario
	if len(args) == 1 {
		name = args[0]
	}
	scenario, ok := handler.Lookup(name)
	if !ok {
		return fmt.Errorf("unknown scenario %q (use --list to see available scenarios)", name)
	}

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	h := scenario.New()

	useTUI := !noTUI && isatty.IsTerminal(os.Stdout.Fd())
	if !useTUI {
		return h.Handle(ctx, progress.NewPlainReporter(os.Stderr))
	}

	model := progress.NewModel("Running " + scenario.Name)
	p := tea.NewProgram(model, tea.WithAltScreen(), tea.WithContext(ctx))
	reporter := progress.NewTUIReporter(p)

	var handlerErr error
	go func() {
		handlerErr = h.Handle(ctx, reporter)
	}()
	if _, err := p.Run(); err != nil {
		return err
	}
	if handlerErr != nil && !errors.Is(handlerErr, context.Canceled) {
		return handlerErr
	}
	return nil
}

func listScenarios(w io.Writer) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "SCENARIO\tDESCRIPTION")
	for _, s := range handler.Scenarios() {
		fmt.Fprintf(tw, "%s\t%s\n", s.Name, s.Description)
	}
	return tw.Flush()
}
