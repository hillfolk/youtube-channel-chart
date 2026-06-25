package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Styles mirror the palette used by internal/progress so both samples share a
// consistent look.
var (
	titleStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("12"))
	cursorStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("12")).Bold(true)
	doneStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("2"))
	mutedStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	hintStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("8")).Italic(true)
	promptStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("6"))
	boxStyle    = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("12")).
			Padding(0, 2).
			Margin(1, 0)
)

// View renders the current model. It is a pure function of the model state,
// which is what makes the program straightforward to reason about and test.
func (m Model) View() string {
	if m.quitting {
		return ""
	}

	var sb strings.Builder
	sb.WriteString(titleStyle.Render("Tasks"))
	fmt.Fprintf(&sb, "  %s\n\n", mutedStyle.Render(m.summary()))

	if len(m.tasks) == 0 {
		sb.WriteString(mutedStyle.Render("  no tasks — press a to add one"))
		sb.WriteString("\n")
	}
	for i, t := range m.tasks {
		sb.WriteString(m.renderRow(i, t))
		sb.WriteString("\n")
	}

	sb.WriteString("\n")
	if m.adding {
		fmt.Fprintf(&sb, "%s %s%s\n",
			promptStyle.Render("new task:"), m.input, cursorStyle.Render("▏"))
		sb.WriteString(hintStyle.Render("enter to add · esc to cancel"))
	} else {
		sb.WriteString(hintStyle.Render("↑/↓ move · space toggle · a add · d delete · q quit"))
	}
	sb.WriteString("\n")

	return boxStyle.Render(sb.String())
}

// renderRow formats one task line: a cursor marker, a checkbox, and the title,
// with completed tasks dimmed and struck-through in spirit (via colour).
func (m Model) renderRow(i int, t Task) string {
	cursor := "  "
	if i == m.cursor && !m.adding {
		cursor = cursorStyle.Render("> ")
	}

	box, title := "[ ]", t.Title
	if t.Done {
		box = doneStyle.Render("[x]")
		title = doneStyle.Render(t.Title)
	}
	return fmt.Sprintf("%s%s %s", cursor, box, title)
}

// summary reports how many tasks are complete, e.g. "1/3 done".
func (m Model) summary() string {
	done := 0
	for _, t := range m.tasks {
		if t.Done {
			done++
		}
	}
	return fmt.Sprintf("%d/%d done", done, len(m.tasks))
}
