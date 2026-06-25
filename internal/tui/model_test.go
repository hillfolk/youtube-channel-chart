package tui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// key builds a KeyMsg from its string form the way Bubble Tea delivers it, so
// tests can drive Update exactly as a real key press would.
func key(s string) tea.KeyMsg {
	switch s {
	case "enter":
		return tea.KeyMsg{Type: tea.KeyEnter}
	case "esc":
		return tea.KeyMsg{Type: tea.KeyEscape}
	case "backspace":
		return tea.KeyMsg{Type: tea.KeyBackspace}
	case " ":
		return tea.KeyMsg{Type: tea.KeySpace}
	case "ctrl+c":
		return tea.KeyMsg{Type: tea.KeyCtrlC}
	default:
		return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
	}
}

// send pushes a sequence of keystrokes through Update and returns the final
// concrete Model, keeping the table tests terse.
func send(t *testing.T, m Model, keys ...string) Model {
	t.Helper()
	var model tea.Model = m
	for _, k := range keys {
		model, _ = model.Update(key(k))
	}
	got, ok := model.(Model)
	require.True(t, ok, "Update must return a tui.Model")
	return got
}

func TestNewModel_Seeded(t *testing.T) {
	m := NewModel()
	require.Len(t, m.tasks, 3)
	assert.Equal(t, 0, m.cursor)
	assert.Equal(t, "1/3 done", m.summary())
}

func TestCursor_MovesAndClamps(t *testing.T) {
	m := NewModel()

	// Clamps at the top: moving up from row 0 stays put.
	assert.Equal(t, 0, send(t, m, "up").cursor)

	// Walks down to the last row and clamps there.
	got := send(t, m, "down", "down", "down", "down")
	assert.Equal(t, len(m.tasks)-1, got.cursor)

	// j/k are vim-style aliases for down/up.
	assert.Equal(t, 1, send(t, m, "j").cursor)
	assert.Equal(t, 0, send(t, m, "j", "k").cursor)
}

func TestToggle_FlipsSelectedTask(t *testing.T) {
	m := NewModel()
	require.False(t, m.tasks[1].Done)

	got := send(t, m, "down", " ")
	assert.True(t, got.tasks[1].Done, "space should mark the selected task done")

	got = send(t, got, "enter")
	assert.False(t, got.tasks[1].Done, "enter should toggle it back")
}

func TestAdd_CommitsTrimmedTitleAndSelectsIt(t *testing.T) {
	m := NewModel()
	before := len(m.tasks)

	got := send(t, m, "a", "h", "i", " ", "enter")

	require.Len(t, got.tasks, before+1)
	assert.Equal(t, "hi", got.tasks[before].Title, "title should be trimmed")
	assert.Equal(t, before, got.cursor, "cursor should follow the new task")
	assert.False(t, got.adding, "enter should leave add mode")
}

func TestAdd_EscCancelsWithoutAppending(t *testing.T) {
	m := NewModel()
	got := send(t, m, "a", "x", "esc")

	assert.Len(t, got.tasks, len(m.tasks))
	assert.False(t, got.adding)
	assert.Empty(t, got.input)
}

func TestAdd_BackspaceHandlesMultiByteRunes(t *testing.T) {
	m := NewModel()
	// "한글" then one backspace should leave a single rune intact, not a
	// half-deleted multi-byte sequence.
	got := send(t, m, "a", "한", "글", "backspace")
	assert.Equal(t, "한", got.input)
}

func TestAdd_EmptyInputIsDiscarded(t *testing.T) {
	m := NewModel()
	got := send(t, m, "a", " ", "enter")

	assert.Len(t, got.tasks, len(m.tasks), "whitespace-only input must not add a task")
	assert.False(t, got.adding)
}

func TestDelete_RemovesSelectedAndClampsCursor(t *testing.T) {
	m := NewModel()

	// Delete the last task while it is selected; cursor must stay in range.
	got := send(t, m, "down", "down", "d")
	require.Len(t, got.tasks, len(m.tasks)-1)
	assert.Equal(t, len(got.tasks)-1, got.cursor)
	assert.Less(t, got.cursor, len(got.tasks))
}

func TestQuit_KeysRequestQuit(t *testing.T) {
	for _, k := range []string{"q", "esc", "ctrl+c"} {
		t.Run(k, func(t *testing.T) {
			model, cmd := NewModel().Update(key(k))
			require.NotNil(t, cmd, "%q should emit a command", k)
			assert.Equal(t, tea.Quit(), cmd(), "%q should request quit", k)
			assert.True(t, model.(Model).quitting)
		})
	}
}

func TestView_RendersTasksAndHints(t *testing.T) {
	out := NewModel().View()
	assert.Contains(t, out, "Tasks")
	assert.Contains(t, out, "write README")
	assert.Contains(t, out, "space toggle")

	adding := send(t, NewModel(), "a", "h", "i")
	assert.Contains(t, adding.View(), "new task:")
	assert.Contains(t, adding.View(), "hi")
}
