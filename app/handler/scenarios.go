package handler

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/OWNER/go-cli-app-template/internal/progress"
)

// DefaultScenario is the scenario run when none is named on the command line.
// It maps to SampleHandler so the original demo behaviour is preserved.
const DefaultScenario = "pipeline"

// Scenario is a named, situational sample. Each one demonstrates a different
// real-world progress pattern while depending only on progress.Reporter, so the
// same logic renders as an interactive TUI or as plain CI output unchanged.
type Scenario struct {
	Name        string
	Description string
	New         func() progress.Handler
}

// scenarios is the ordered registry. Order controls how `run --list` prints.
var scenarios = []Scenario{
	{
		Name:        DefaultScenario,
		Description: "Sequential multi-step pipeline (fetch → transform → validate → publish).",
		New:         func() progress.Handler { return NewSampleHandler() },
	},
	{
		Name:        "download",
		Description: "A single long step with a large item count, like a chunked file download.",
		New:         func() progress.Handler { return downloadHandler{} },
	},
	{
		Name:        "fanout",
		Description: "Concurrent workers advancing one shared progress bar (parallel fan-out).",
		New:         func() progress.Handler { return fanoutHandler{} },
	},
	{
		Name:        "retry",
		Description: "Transient failures recovered with exponential backoff before succeeding.",
		New:         func() progress.Handler { return retryHandler{} },
	},
	{
		Name:        "failure",
		Description: "A pipeline that fails partway and surfaces the error (the error path).",
		New:         func() progress.Handler { return failureHandler{} },
	},
	{
		Name:        "migrate",
		Description: "Large batch ETL across phases (export → transform → load → verify).",
		New:         func() progress.Handler { return migrateHandler{} },
	},
}

// Scenarios returns the registered scenarios in display order.
func Scenarios() []Scenario {
	out := make([]Scenario, len(scenarios))
	copy(out, scenarios)
	return out
}

// Lookup returns the scenario registered under name, if any.
func Lookup(name string) (Scenario, bool) {
	for _, s := range scenarios {
		if s.Name == name {
			return s, true
		}
	}
	return Scenario{}, false
}

// advanceN advances r total times, waiting per between each tick. It honours
// cancellation: on ctx.Done it reports Fail once and returns the context error,
// so callers can simply `return err` to abort the whole run cleanly.
func advanceN(ctx context.Context, r progress.Reporter, total int, per time.Duration) error {
	for i := 0; i < total; i++ {
		select {
		case <-ctx.Done():
			r.Fail(ctx.Err())
			return ctx.Err()
		case <-time.After(per):
			r.Advance()
		}
	}
	return nil
}

// downloadHandler models a single determinate task with many small units of
// work — the classic "downloading X / Y chunks" progress bar.
type downloadHandler struct{}

func (downloadHandler) Handle(ctx context.Context, r progress.Reporter) error {
	const chunks = 40
	r.StartStep("download asset", chunks)
	if err := advanceN(ctx, r, chunks, 40*time.Millisecond); err != nil {
		return err
	}
	r.CompleteStep()
	r.Done()
	return nil
}

// fanoutHandler runs a fixed worker pool that drains a job queue, with every
// worker calling Advance() on the SAME step concurrently. It demonstrates that
// the Reporter contract is safe for concurrent use.
type fanoutHandler struct{}

func (fanoutHandler) Handle(ctx context.Context, r progress.Reporter) error {
	const (
		workers = 4
		jobs    = 40
	)

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	r.StartStep("fan-out workers", jobs)

	queue := make(chan int)
	var (
		wg       sync.WaitGroup
		errOnce  sync.Once
		firstErr error
	)

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range queue {
				select {
				case <-ctx.Done():
					errOnce.Do(func() { firstErr = ctx.Err() })
					cancel()
					return
				case <-time.After(50 * time.Millisecond):
					r.Advance()
				}
			}
		}()
	}

	for i := 0; i < jobs; i++ {
		select {
		case <-ctx.Done():
			i = jobs // stop feeding; workers are unwinding
		case queue <- i:
		}
	}
	close(queue)
	wg.Wait()

	// If the context was cancelled before any worker picked up a job (e.g. an
	// already-cancelled ctx), no worker recorded the error — catch it here.
	if firstErr == nil {
		firstErr = ctx.Err()
	}
	if firstErr != nil {
		r.Fail(firstErr)
		return firstErr
	}
	r.CompleteStep()
	r.Done()
	return nil
}

// retryHandler demonstrates resilient control flow: an operation that fails
// transiently and is retried with exponential backoff until it succeeds. Each
// attempt is shown as its own step so the backoff cadence is visible.
type retryHandler struct{}

func (retryHandler) Handle(ctx context.Context, r progress.Reporter) error {
	const maxAttempts = 3
	backoff := 150 * time.Millisecond

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		last := attempt == maxAttempts
		label := fmt.Sprintf("connect (attempt %d/%d)", attempt, maxAttempts)
		if !last {
			label += " — will retry"
		}

		r.StartStep(label, 5)
		if err := advanceN(ctx, r, 5, 70*time.Millisecond); err != nil {
			return err
		}
		r.CompleteStep()

		if last {
			break
		}

		// Transient failure: wait out the backoff window, but stay cancellable.
		select {
		case <-ctx.Done():
			r.Fail(ctx.Err())
			return ctx.Err()
		case <-time.After(backoff):
			backoff *= 2
		}
	}

	r.Done()
	return nil
}

// failureHandler runs partway and then fails, exercising the error path: it
// reports Fail and returns a non-nil error WITHOUT ever calling Done.
type failureHandler struct{}

func (failureHandler) Handle(ctx context.Context, r progress.Reporter) error {
	r.StartStep("preflight checks", 6)
	if err := advanceN(ctx, r, 6, 60*time.Millisecond); err != nil {
		return err
	}
	r.CompleteStep()

	r.StartStep("apply migration", 10)
	if err := advanceN(ctx, r, 4, 60*time.Millisecond); err != nil {
		return err
	}
	err := errors.New(`migration 0007: column "email" already exists`)
	r.Fail(err)
	return err
}

// migrateHandler models a large batch job moving many records through several
// phases — the kind of long ETL run where per-phase counts matter.
type migrateHandler struct{}

func (migrateHandler) Handle(ctx context.Context, r progress.Reporter) error {
	phases := []struct {
		name string
		n    int
		per  time.Duration
	}{
		{"export rows", 50, 12 * time.Millisecond},
		{"transform", 50, 10 * time.Millisecond},
		{"load", 50, 14 * time.Millisecond},
		{"verify", 25, 16 * time.Millisecond},
	}
	for _, p := range phases {
		r.StartStep(p.name, p.n)
		if err := advanceN(ctx, r, p.n, p.per); err != nil {
			return err
		}
		r.CompleteStep()
	}
	r.Done()
	return nil
}
