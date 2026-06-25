package cmd

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/mattn/go-isatty"
	"github.com/spf13/cobra"

	"github.com/OWNER/go-cli-app-template/internal/growthtui"
	"github.com/OWNER/go-cli-app-template/internal/youtube"
)

var (
	growthDemo    bool
	growthNoTUI   bool
	growthRecord  bool
	growthMetric  string
	growthAPIKey  string
	growthDataDir string
)

var growthCmd = &cobra.Command{
	Use:   "growth [target ...]",
	Short: "Chart the growth story of a YouTube channel or video in the terminal",
	Long: `growth visualises how a YouTube channel or video has grown over time as an
interactive terminal chart: subscribers, views, likes and more, plotted with a
Braille line chart alongside a narrated "growth story" (milestones, biggest
days, average gains).

Targets may be channel handles, channel ids, video ids, or full URLs, e.g.:

  growth @mkbhd
  growth https://www.youtube.com/watch?v=dQw4w9WgXcQ
  growth UCBJycsmduvYEL83R_U4JriQ @LinusTechTips

DATA SOURCE
  The YouTube Data API only returns *current* statistics, so a real growth
  history is built up by recording one snapshot per run over days/weeks. Use
  --record to persist each fetch; subsequent runs chart the accumulated series.
  Provide an API key via --api-key or the YOUTUBE_API_KEY environment variable.

  With --demo (the default when no target and no API key are given) the program
  generates a complete, deterministic sample history so you can explore the UI
  immediately, with no key and no network.

KEYS (interactive)
  h/l ←/→  switch metric    tab  next target    1-4 / r  time range    q  quit`,
	Args: cobra.ArbitraryArgs,
	RunE: growthE,
}

func init() {
	f := growthCmd.Flags()
	f.BoolVar(&growthDemo, "demo", false, "use generated sample data (no API key needed)")
	f.BoolVar(&growthNoTUI, "no-tui", false, "print a static report instead of the interactive TUI")
	f.BoolVar(&growthRecord, "record", false, "persist each fetched snapshot to build history over time")
	f.StringVar(&growthMetric, "metric", "", "metric to focus first (subscribers|views|videos|likes|comments)")
	f.StringVar(&growthAPIKey, "api-key", "", "YouTube Data API key (or set YOUTUBE_API_KEY)")
	f.StringVar(&growthDataDir, "data-dir", "", "directory for stored histories (default: per-user config dir)")
	rootCmd.AddCommand(growthCmd)
}

func growthE(cmd *cobra.Command, args []string) error {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	provider, demo, err := newProvider()
	if err != nil {
		return err
	}

	targets := args
	if len(targets) == 0 {
		if !demo {
			return errors.New("no target given; pass a channel/video, or use --demo to explore sample data")
		}
		targets = []string{"@demo-creator", "dQw4w9WgXcQ"} // a sample channel and video
	}

	histories := make([]youtube.History, 0, len(targets))
	for _, in := range targets {
		t, err := provider.Resolve(ctx, in)
		if err != nil {
			return fmt.Errorf("resolve %q: %w", in, err)
		}
		h, err := provider.History(ctx, t)
		if err != nil {
			return fmt.Errorf("load history for %q: %w", in, err)
		}
		histories = append(histories, h)
	}

	model := growthtui.NewModel(histories)
	if mi := initialMetric(histories); mi >= 0 {
		model = model.WithMetric(mi)
	}

	useTUI := !growthNoTUI && isatty.IsTerminal(os.Stdout.Fd())
	if !useTUI {
		// Static report: assume a comfortable width for the chart.
		model = model.WithSize(96, 30)
		fmt.Fprintln(cmd.OutOrStdout(), model.RenderStatic())
		return nil
	}

	p := tea.NewProgram(model, tea.WithAltScreen(), tea.WithContext(ctx))
	if _, err := p.Run(); err != nil && !errors.Is(err, context.Canceled) {
		return err
	}
	return nil
}

// newProvider chooses between the live API provider and the offline demo
// generator. Demo mode is selected explicitly via --demo, or implicitly when no
// API key is available so the command always does something useful.
func newProvider() (youtube.Provider, bool, error) {
	key := growthAPIKey
	if key == "" {
		key = os.Getenv("YOUTUBE_API_KEY")
	}

	if growthDemo || key == "" {
		return youtube.DemoProvider{}, true, nil
	}

	dir := growthDataDir
	if dir == "" {
		d, err := youtube.DefaultDir()
		if err != nil {
			return nil, false, err
		}
		dir = d
	}
	provider, err := youtube.NewAPIProvider(key, youtube.NewStore(dir), growthRecord)
	if err != nil {
		return nil, false, err
	}
	return provider, false, nil
}

// initialMetric maps the --metric flag onto an index within the first target's
// metric set, returning -1 when unset or unknown.
func initialMetric(histories []youtube.History) int {
	if growthMetric == "" || len(histories) == 0 {
		return -1
	}
	want := youtube.Metric(strings.ToLower(growthMetric))
	for i, mm := range youtube.MetricsFor(histories[0].Target.Kind) {
		if mm == want {
			return i
		}
	}
	return -1
}
