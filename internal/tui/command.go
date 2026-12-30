package tui

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
)

// The first form that matches runs on the line without the leading
// colon or surrounding spaces. An error leaves the line open to edit.
var commands = []struct {
	form *regexp.Regexp
	run  func(*model, string) error
}{
	{regexp.MustCompile("^[0-9]+$"), goToTask},
}

var RunCommand = mkAction("run command", func(m model) (tea.Model, tea.Cmd, error) {
	if err := m.runCommand(strings.TrimSpace(m.textInput.Value())); err != nil {
		m.status = err.Error()
		return m, nil, fmt.Errorf("%w: %w", errUnavailable, err)
	}
	m.closeInput()
	return m, tea.ClearScreen, nil
})

func (m *model) runCommand(line string) error {
	if line == "" {
		return nil
	}
	for _, cmd := range commands {
		if cmd.form.MatchString(line) {
			return cmd.run(m, line)
		}
	}
	return fmt.Errorf("unknown command: %s", line)
}

// goToTask takes a task number in the context, not a row in the view.
func goToTask(m *model, number string) error {
	n := len(m.context.Tasks)
	if n == 0 {
		return fmt.Errorf("no task %s in %s (empty)", number, m.context.Name)
	}
	index, err := strconv.Atoi(number)
	if err != nil || index >= n {
		return fmt.Errorf("no task %s in %s (0–%d)", number, m.context.Name, n-1)
	}
	visible := m.selectTask(index)
	if !visible && m.list.IsFiltered() {
		m.list.ResetFilter()
		m.status = fmt.Sprintf("Cleared the search to show task %d.", index)
	}
	// A matching task can be visible through a search even though
	// its parents are folded. Unfold them for when the search ends.
	if !visible || (m.list.IsFiltered() && len(m.folded) > 0) {
		m.unfoldTo(index)
		m.showTasks(index)
	}
	return nil
}

type commandInputKeys struct{}

func (commandInputKeys) ShortHelp() []key.Binding {
	return []key.Binding{
		key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "run")),
		key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "cancel")),
	}
}

func (k commandInputKeys) FullHelp() [][]key.Binding { return [][]key.Binding{k.ShortHelp()} }
