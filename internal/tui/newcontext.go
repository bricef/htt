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

// New contexts: c opens the input for a new context's name, the line
// below it showing the name htt will store when that isn't what's
// typed; Enter makes the context, with its empty file, and shows its
// tab, or shows the tab of the context of that name there already
// (domain.CreateContext, which also makes it the current context).

// NewContext opens the input for a new context's name.
var NewContext = mkAction("new context", func(m model) (tea.Model, tea.Cmd, error) {
	m.openInput(inputContext, "", -1)
	return m, tea.ClearScreen, nil
})

// CreateContext makes the context named in the input and shows it on
// its tab, saying so; a name that is a context's already shows that
// one. A name htt refuses (done, archive, one with no letter or digit)
// and a failure (another htt busy with the files, a read-only
// directory) are said on the status line, and the input stays open
// with what was typed. An empty input closes, doing nothing.
var CreateContext = mkAction("create context", func(m model) (tea.Model, tea.Cmd, error) {
	typed := strings.TrimSpace(m.textInput.Value())
	if typed == "" {
		m.closeInput()
		return m, tea.ClearScreen, nil
	}
	name, existed, err := domain.CreateContext(m.repo, typed)
	if err != nil {
		if why := refusedName(typed, err); why != "" {
			m.status = why
			return m, nil, fmt.Errorf("%w: %w", errUnavailable, err)
		}
		m.status = failed(err)
		return m, nil, fmt.Errorf("create context %s: %w", typed, err)
	}
	m.closeInput()
	if err := m.showContext(name); err != nil {
		m.status = sentence(err)
		return m, tea.ClearScreen, err
	}
	m.status = fmt.Sprintf("Created context %s.", name)
	if existed {
		m.status = fmt.Sprintf("%s already exists; switched to it.", name)
	}
	return m, tea.ClearScreen, nil
})

// refusedName says why typed, the name in the input trimmed, can't be
// a new context, when err is domain.NewContextName's refusal; "" for
// any other error.
func refusedName(typed string, err error) string {
	switch {
	case errors.Is(err, domain.ErrReservedContextName):
		own, kind := domain.DoneContextName, "completed"
		if strings.EqualFold(domain.ContextFileName(typed), domain.ArchiveContextName) {
			own, kind = domain.ArchiveContextName, "deleted"
		}
		if typed == own {
			return fmt.Sprintf("%s is htt's list of %s tasks; pick another name.", own, kind)
		}
		return fmt.Sprintf("%s is %s, htt's list of %s tasks; pick another name.", typed, own, kind)
	case errors.Is(err, domain.ErrInvalidContextName):
		return fmt.Sprintf("%q has no letter or digit (A-Z, a-z, 0-9) to name a context by.", typed)
	}
	return ""
}

// contextTabs are the tabs: one for each context a user can switch to
// (domain.SwitchableContextNames), then the done tab. Only their names
// are filled in; a tab's tasks are loaded when it's shown.
func contextTabs(repo domain.Repository) ([]*domain.Context, error) {
	names, err := domain.SwitchableContextNames(repo)
	tabs := make([]*domain.Context, 0, len(names)+1)
	for _, name := range names {
		tabs = append(tabs, &domain.Context{Name: name})
	}
	return append(tabs, &domain.Context{Name: domain.DoneContextName}), err
}

// showContext shows the named context on its tab, the tabs listed
// afresh, so that a context made since they were (here, or by another
// htt) has one. It leaves the pointer alone: CreateContext set it.
func (m *model) showContext(name string) error {
	tabs, err := contextTabs(m.repo)
	if err != nil {
		return fmt.Errorf("list contexts: %w", err)
	}
	at := slices.IndexFunc(tabs, func(c *domain.Context) bool { return c.Name == name })
	if at < 0 {
		return fmt.Errorf("%s isn't among the contexts listed", name)
	}
	return showTab(m, tabs, at, nil)
}

// contextPreview is the line below the input for a context's name: the
// name htt will store, when it isn't what's typed; "" otherwise, or
// when htt refuses the name, which Enter says why.
func (m model) contextPreview() string {
	value := m.textInput.Value()
	stored, err := domain.NewContextName(value)
	if err != nil || stored == value {
		return ""
	}
	line := m.styles.muted.Render("  will be ") + stored
	if m.width > 0 {
		line = ansi.Truncate(line, m.width, "…")
	}
	return line
}

// contextInputKeys are the keys the input for a context's name answers
// to, for the help bar.
type contextInputKeys struct{}

func (contextInputKeys) ShortHelp() []key.Binding {
	return []key.Binding{
		key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "create")),
		key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "cancel")),
	}
}

func (k contextInputKeys) FullHelp() [][]key.Binding { return [][]key.Binding{k.ShortHelp()} }
