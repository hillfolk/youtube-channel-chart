// Package tui contains a self-contained, interactive Bubble Tea sample: a
// small task-list ("to-do") program. Where internal/progress demonstrates a
// non-interactive model driven from the outside via p.Send, this package shows
// the other half of Bubble Tea — an interactive Model-Update-View loop driven
// by keyboard input.
//
// The state transitions live as small, pure methods (moveUp, toggle, addTask,
// …) that take a Model and return a Model. Keeping them free of any tea
// dependency makes the program's logic unit-testable without ever starting a
// terminal program.
package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// Task is a single to-do item shown in the list.
type Task struct {
	Title string
	Done  bool
}

// Model is the Bubble Tea model for the interactive task-list sample.
//
// It has two input modes. In normal mode the arrow keys move the cursor and
// space toggles the selected task. Pressing "a" enters add mode, where typed
// runes accumulate in input until enter commits a new task or esc cancels.
type Model struct {
	tasks    []Task
	cursor   int    // index of the highlighted task
	adding   bool   // true while typing a new task (add mode)
	input    string // buffer for the task title being typed
	quitting bool
}

// NewModel returns a Model seeded with a few sample tasks so the program shows
// something meaningful on first launch.
func NewModel() Model {
	return Model{
		tasks: []Task{
			{Title: "write README", Done: true},
			{Title: "add tui sample", Done: false},
			{Title: "tag release", Done: false},
		},
	}
}

func (m Model) Init() tea.Cmd { return nil }

// Update routes each message to a pure state transition. Key handling is split
// by mode: add mode captures text input, normal mode drives the list. ctrl+c
// quits from anywhere.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	key, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}

	if key.String() == "ctrl+c" {
		m.quitting = true
		return m, tea.Quit
	}

	if m.adding {
		return m.updateAdding(key), nil
	}
	return m.updateNormal(key)
}

// updateNormal handles keys while browsing the list.
func (m Model) updateNormal(key tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch key.String() {
	case "q", "esc":
		m.quitting = true
		return m, tea.Quit
	case "up", "k":
		return m.moveUp(), nil
	case "down", "j":
		return m.moveDown(), nil
	case " ", "enter":
		return m.toggle(), nil
	case "a":
		m.adding = true
		m.input = ""
		return m, nil
	case "d", "x":
		return m.deleteTask(), nil
	}
	return m, nil
}

// updateAdding handles keys while typing a new task title.
func (m Model) updateAdding(key tea.KeyMsg) tea.Model {
	switch key.String() {
	case "enter":
		m = m.commitInput()
	case "esc":
		m.adding = false
		m.input = ""
	case "backspace":
		m.input = trimLastRune(m.input)
	default:
		if key.Type == tea.KeyRunes {
			m.input += string(key.Runes)
		}
	}
	return m
}

// moveUp moves the cursor toward the top, clamping at the first row.
func (m Model) moveUp() Model {
	if m.cursor > 0 {
		m.cursor--
	}
	return m
}

// moveDown moves the cursor toward the bottom, clamping at the last row.
func (m Model) moveDown() Model {
	if m.cursor < len(m.tasks)-1 {
		m.cursor++
	}
	return m
}

// toggle flips the Done flag of the selected task. It is a no-op on an empty
// list.
func (m Model) toggle() Model {
	if m.cursor >= 0 && m.cursor < len(m.tasks) {
		m.tasks[m.cursor].Done = !m.tasks[m.cursor].Done
	}
	return m
}

// commitInput appends the trimmed input as a new task, selects it, and leaves
// add mode. Whitespace-only input is discarded.
func (m Model) commitInput() Model {
	title := strings.TrimSpace(m.input)
	if title != "" {
		m.tasks = append(m.tasks, Task{Title: title})
		m.cursor = len(m.tasks) - 1
	}
	m.adding = false
	m.input = ""
	return m
}

// deleteTask removes the selected task and keeps the cursor in range.
func (m Model) deleteTask() Model {
	if m.cursor < 0 || m.cursor >= len(m.tasks) {
		return m
	}
	m.tasks = append(m.tasks[:m.cursor], m.tasks[m.cursor+1:]...)
	if m.cursor > 0 && m.cursor >= len(m.tasks) {
		m.cursor = len(m.tasks) - 1
	}
	return m
}

// trimLastRune drops the final rune of s, correctly handling multi-byte
// (e.g. UTF-8) characters where slicing by byte would corrupt the string.
func trimLastRune(s string) string {
	r := []rune(s)
	if len(r) == 0 {
		return s
	}
	return string(r[:len(r)-1])
}
