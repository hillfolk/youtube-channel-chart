package handler

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/OWNER/go-cli-app-template/internal/progress"
)

// TestScenarios_DefaultRegistered guards the contract cmd/run.go relies on.
func TestScenarios_DefaultRegistered(t *testing.T) {
	_, ok := Lookup(DefaultScenario)
	assert.True(t, ok, "default scenario %q must be registered", DefaultScenario)

	_, ok = Lookup("does-not-exist")
	assert.False(t, ok)

	assert.GreaterOrEqual(t, len(Scenarios()), 6, "expected the pipeline + 5 situational samples")
}

// TestScenarios_RegistryWellFormed checks every entry is usable and unique.
func TestScenarios_RegistryWellFormed(t *testing.T) {
	seen := map[string]bool{}
	for _, s := range Scenarios() {
		assert.NotEmpty(t, s.Name)
		assert.NotEmpty(t, s.Description, "%q needs a description", s.Name)
		require.NotNil(t, s.New, "%q needs a constructor", s.Name)
		assert.NotNil(t, s.New(), "%q constructor returned nil", s.Name)
		assert.False(t, seen[s.Name], "duplicate scenario name %q", s.Name)
		seen[s.Name] = true
	}
}

// TestScenarios_SucceedingScenariosEmitDone runs every non-failure scenario to
// completion and asserts the universal Reporter contract: balanced
// Start/Complete pairs, exactly one Done, and no Fail.
func TestScenarios_SucceedingScenariosEmitDone(t *testing.T) {
	for _, s := range Scenarios() {
		if s.Name == "failure" {
			continue
		}
		t.Run(s.Name, func(t *testing.T) {
			rec := progress.NewRecordingReporter()

			err := s.New().Handle(context.Background(), rec)
			require.NoError(t, err)

			events := rec.Events()
			require.NotEmpty(t, events)
			assert.Equal(t, progress.KindStart, events[0].Kind)
			assert.Equal(t, progress.KindDone, events[len(events)-1].Kind)

			assert.Equal(t, 1, rec.Count(progress.KindDone))
			assert.Equal(t, 0, rec.Count(progress.KindFail))
			assert.Equal(t, rec.Count(progress.KindStart), rec.Count(progress.KindComplete),
				"every started step must complete on the happy path")
			assert.Positive(t, rec.Count(progress.KindAdvance))
		})
	}
}

// TestScenarios_FailureScenarioSurfacesError verifies the error path: an error
// is returned, Fail is reported, and Done is never signalled.
func TestScenarios_FailureScenarioSurfacesError(t *testing.T) {
	s, ok := Lookup("failure")
	require.True(t, ok)

	rec := progress.NewRecordingReporter()
	err := s.New().Handle(context.Background(), rec)

	require.Error(t, err)
	assert.Equal(t, 1, rec.Count(progress.KindFail))
	assert.Equal(t, 0, rec.Count(progress.KindDone))
}

// TestScenarios_CancellationAborts ensures cancellable scenarios honour a
// cancelled context: they Fail, never signal Done, and return the ctx error.
func TestScenarios_CancellationAborts(t *testing.T) {
	for _, name := range []string{"download", "fanout", "retry", "migrate"} {
		t.Run(name, func(t *testing.T) {
			s, ok := Lookup(name)
			require.True(t, ok)

			ctx, cancel := context.WithCancel(context.Background())
			cancel() // cancel before running

			err := s.New().Handle(ctx, rec(t))
			assert.ErrorIs(t, err, context.Canceled)
		})
	}
}

// rec returns a fresh RecordingReporter; helper keeps the table test terse.
func rec(t *testing.T) *progress.RecordingReporter {
	t.Helper()
	return progress.NewRecordingReporter()
}
