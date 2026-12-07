package tui

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/bricef/htt/internal/domain"
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

// Moving a task: m opens the input for the context to move the selected
// task to, the other contexts offered as completions (Tab) and the line
// below saying what Enter will do with the name typed; Enter moves the
// task, with its subtasks, as `htt todo move` does, to the context
// domain.ContextTarget names (Context.MoveToTarget), found again by its
// line in the file as it is then (onShown). The TUI stays on its tab.
// Enter on done completes the task instead, as x does
// (completeInstead); a task already completed moves there as it is,
// alone and without x's question (domain.Context.IntoDone).

// MoveTask opens the input for the context to move the selected task
// to. With no task on show it does nothing, as the other task keys do.
var MoveTask = mkAction("move to context", func(m model) (tea.Model, tea.Cmd, error) {
	it, ok := m.selectedTask()
	if !ok {
		return m, nil, errNoTaskSelected
	}
	m.openInput(inputMove, "", it.index)
	return m, tea.ClearScreen, nil
})

// MoveToContext moves the task the input was opened for, with its
// subtasks, to the context named in the input, and says so; the tabs
// are listed afresh, so a context the move made has one. A name htt
// refuses (the context the task is in, in any spelling; one with no
// letter or digit), a task that can't move (only its link), and a
// failure (another htt busy with the files, a read-only directory) are
// said on the status line, and the input stays open with what was
// typed. The task changed or removed elsewhere is said there too, and
// the input closes, nothing moved. An empty input closes, doing
// nothing. Done, in any spelling, from another tab, completes the task
// as x does (completeInstead); a task already completed moves there as
// it is, alone, nothing asked (domain.Context.IntoDone).
var MoveToContext = mkAction("move task", func(m model) (tea.Model, tea.Cmd, error) {
	typed := strings.TrimSpace(m.textInput.Value())
	if typed == "" {
		m.closeInput()
		return m, tea.ClearScreen, nil
	}
	toDone := domain.MovesToDone(typed) && m.context.Name != domain.DoneContextName
	if toDone && !m.editingCompleted() {
		return completeInstead(m)
	}
	index := m.editIndex
	var moved []*domain.Task
	var to string
	err := m.onShown(index, m.editRaw, changedElsewhere(index, "nothing was moved"), func(c *domain.Context, at int) error {
		if toDone { // already completed: it goes as it is, alone, as `htt todo move N done` sends it
			task, completed, err := c.IntoDone(strID(at), domain.SubtasksLeave)
			moved, to = append([]*domain.Task{task}, completed...), domain.DoneContextName
			if task == nil { // found by its line, so completed: never open
				moved = completed
			}
			return err
		}
		var err error
		moved, to, err = c.MoveToTarget(strID(at), typed)
		return err
	})
	switch {
	case errors.Is(err, errGone):
		m.closeInput()
		return m, tea.ClearScreen, err
	case err != nil:
		if why := refusedMove(m.context.Name, typed, err); why != "" {
			m.status = why
			return m, nil, fmt.Errorf("%w: %w", errUnavailable, err)
		}
		return m, nil, fmt.Errorf("move task %d to %s: %w", index, typed, err) // onShown said why
	}
	m.closeInput()
	m.status = movedNote(moved, to)
	if err := refresh(&m); err != nil {
		m.status = sentence(err)
		return m, tea.ClearScreen, err
	}
	m.showTasks(-1) // the cursor's row: the task that took the moved one's place
	if err := m.listTabs(); err != nil {
		m.logger.Error("list the tabs after a move", "err", err)
	}
	return m, tea.ClearScreen, nil
})

// completeInstead is Enter on done (in any spelling, from a tab other
// than done's): what x does on the task the input was opened for, found
// by its line as a move finds it (completeShown). The input closes, and
// x's question about open subtasks, its status lines and its selection
// follow. A failure to save (another htt busy, a read-only directory)
// says what x's says, and the input stays open to try again, as it
// does for a move.
func completeInstead(m model) (tea.Model, tea.Cmd, error) {
	next, cmd, err := completeShown(m, m.editIndex, m.editRaw)
	nm, ok := next.(model)
	if !ok {
		return next, cmd, err
	}
	if err != nil && !errors.Is(err, errUnavailable) { // completeShown said why
		return nm, cmd, err
	}
	nm.closeInput()
	if cmd == nil {
		cmd = tea.ClearScreen
	}
	return nm, cmd, err
}

// editingCompleted reports whether the task the input was opened for is
// completed already, by its line: Enter on done moves it as it is.
func (m model) editingCompleted() bool {
	t, err := domain.NewTask(m.editRaw)
	return err == nil && t.Completed
}

// refusedMove says why the task can't move to the context typed, the
// name in the input trimmed, from current, when err is a refusal
// (the task is there already, the name has no letter or digit, the task
// is only its link); "" for any other error.
func refusedMove(current, typed string, err error) string {
	switch {
	case errors.Is(err, domain.ErrMoveToCurrent):
		return fmt.Sprintf("The task is in %s already; pick another context.", current)
	case errors.Is(err, domain.ErrOnlyLink):
		return "The task has no text besides its link, which it would lose in another context."
	}
	return refusedName(typed, err)
}

// movedNote is the status line after a move: the task, by its words
// (Entry: no priority, dates or key:value annotations), cut to 40
// characters, or its line when it has none, and how many subtasks went
// with it.
func movedNote(moved []*domain.Task, to string) string {
	text := moved[0].Entry()
	if strings.TrimSpace(text) == "" {
		text = moved[0].Raw
	}
	if r := []rune(text); len(r) > 40 {
		text = string(r[:39]) + "…"
	}
	what := `"` + text + `"`
	if n := len(moved) - 1; n > 0 {
		what += " and " + plural(n, "subtask")
	}
	return fmt.Sprintf("Moved %s to %s.", what, to)
}

// listTabs lists the tabs afresh (contextTabs), keeping the one shown
// selected, so a context made since they were listed, by a move here or
// by another htt, has one. When the listing fails, or doesn't list the
// context shown, the tabs stay as they were.
func (m *model) listTabs() error {
	tabs, err := contextTabs(m.repo)
	if err != nil {
		return fmt.Errorf("list contexts: %w", err)
	}
	at := slices.IndexFunc(tabs, func(c *domain.Context) bool { return c.Name == m.context.Name })
	if at < 0 {
		return fmt.Errorf("%s isn't among the contexts listed", m.context.Name)
	}
	m.contexts, m.contextCursor = tabs, at
	return nil
}

// moveTargets are the contexts the input for a move offers, from names,
// the contexts listed when it opened: every one but shown, the context
// the task is in, then done and the archive, unless shown, which are
// always there to move to.
func moveTargets(names []string, shown string) []string {
	var out []string
	for _, n := range names {
		if n != shown && n != domain.DoneContextName && n != domain.ArchiveContextName {
			out = append(out, n)
		}
	}
	for _, own := range []string{domain.DoneContextName, domain.ArchiveContextName} {
		if own != shown {
			out = append(out, own)
		}
	}
	return out
}

// movePreview is the line below the input for a move: while it's
// empty, the contexts it offers; then what Enter does with the name
// typed, by domain.ContextTarget among the contexts listed when it
// opened: the new context it makes, or the name htt stores when that
// isn't what's typed. "" for a context there as typed, and for a name
// Enter refuses, which it says why.
func (m model) movePreview() string {
	value := m.textInput.Value()
	var line string
	if strings.TrimSpace(value) == "" {
		line = m.styles.muted.Render("  contexts: ") + strings.Join(moveTargets(m.names, m.context.Name), ", ")
	} else {
		name, exists, err := domain.ContextTarget(m.names, value)
		switch {
		case err != nil, name == m.context.Name:
			return ""
		case domain.MovesToDone(value) && m.editingCompleted():
			line = m.styles.muted.Render("  already completed; moves as it is")
		case domain.MovesToDone(value):
			line = m.styles.muted.Render("  completes the task, as x does")
		case !exists:
			line = m.styles.muted.Render("  new context ") + name
		case name != value:
			line = m.styles.muted.Render("  will be ") + name
		default:
			return ""
		}
	}
	if m.width > 0 {
		line = ansi.Truncate(line, m.width, "…")
	}
	return line
}

// moveInputKeys are the keys the input for a move answers to, for the
// help bar.
type moveInputKeys struct{}

func (moveInputKeys) ShortHelp() []key.Binding {
	return []key.Binding{
		key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "move")),
		key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "cancel")),
		key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "complete")),
		key.NewBinding(key.WithKeys("ctrl+n"), key.WithHelp("ctrl+n/p", "other contexts")),
	}
}

func (k moveInputKeys) FullHelp() [][]key.Binding { return [][]key.Binding{k.ShortHelp()} }
