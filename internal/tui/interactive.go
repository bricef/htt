package tui

import (
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"

	"github.com/bricef/htt/internal/domain"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	lipgloss "github.com/charmbracelet/lipgloss"
)

// Options configures a TUI model. The zero value discards diagnostics
// and uses the default theme.
type Options struct {
	Logger *slog.Logger // diagnostics; nil discards them
	Theme  Theme        // the zero Theme means the default theme

	// UpdateNotice, if set, blocks until the update check has finished
	// and returns a one-line notice, or "" when there's nothing to say.
	// The TUI calls it in the background and shows the notice on the
	// status line.
	UpdateNotice func() string
}

// updateNoticeMsg carries a newer-version notice to Update.
type updateNoticeMsg string

type model struct {
	repo          domain.Repository
	context       *domain.Context
	list          list.Model // the current context's tasks; owns the cursor and the search
	contexts      []*domain.Context
	contextCursor int
	width         int
	height        int
	keys          KeyBindingController
	showHelp      bool
	input         inputMode           // what the task input is open for
	editIndex     int                 // inputEdit, inputSubtask, inputMove: the index of the task being edited, the parent, or the task moving
	editRaw       string              // inputEdit, inputSubtask, inputMove: its line when the input opened
	editGone      bool                // inputEdit, inputSubtask, inputMove: a reload found the task changed or removed (followInput)
	tags          map[string][]string // tags to complete, by sigil; gathered when the input opens
	names         []string            // inputMove: the contexts listed when the input opened (move.go)
	textInput     textinput.Model
	logger        *slog.Logger // diagnostics; never the terminal
	status        string       // one-line message for the user; cleared on the next key
	styles        styles       // colours from the theme
	updateNotice  func() string
	now           func() time.Time // the clock searches use for due-date filters
	datesChecked  *domain.Context  // the context noteDateWarnings last looked at
	datesWarned   map[string]bool  // the date warnings shown so far; see noteDateWarnings
	folded        map[string]bool  // folded tasks, by foldKey, for the session
	asking        *question        // the question x (or m with done) asked about open subtasks, until the next key
	notice        string           // an update notice that came while asking, for after the answer
	seen          fileLook         // the last look at the file shown (watch.go)
}

var controller = NewKeyBindingController().
	AddShortBinding(Help, key.NewBinding(
		key.WithKeys("?"),
		key.WithHelp("?", "toggle help"),
	)).
	AddShortBinding(Quit, key.NewBinding(
		key.WithKeys("q", "esc", "ctrl+c"),
		key.WithHelp("q", "quit"),
	)).
	AddShortBinding(CommandMode, key.NewBinding(
		key.WithKeys(":"),
		key.WithHelp(":", "command mode"),
	)).
	// Moving, paging and searching belong to the list (see listOwns);
	// these entries only list them in the help.
	AddShortBinding(Noop, listKeys().Filter).
	AddBinding(Noop, listKeys().CursorUp).
	AddBinding(Noop, listKeys().CursorDown).
	AddBinding(Noop, listKeys().PrevPage).
	AddBinding(Noop, listKeys().NextPage).
	AddBinding(Do, key.NewBinding(
		key.WithKeys("x"),
		key.WithHelp("x", "do"),
	)).
	AddBinding(Delete, key.NewBinding(
		key.WithKeys("d"),
		key.WithHelp("d", "delete"),
	)).
	AddBinding(MoveTask, key.NewBinding(
		key.WithKeys("m"),
		key.WithHelp("m", "move to context"),
	)).
	AddBinding(NextContext, key.NewBinding(
		key.WithKeys("right", "l"),
		key.WithHelp("→/l", "move right"),
	)).
	AddBinding(PreviousContext, key.NewBinding(
		key.WithKeys("left", "h"),
		key.WithHelp("←/h", "move left"),
	)).
	AddBinding(NewContext, key.NewBinding(
		key.WithKeys("c"),
		key.WithHelp("c", "new context"),
	)).
	AddBinding(EditFile, key.NewBinding(
		key.WithKeys("f"),
		key.WithHelp("f", "edit file"),
	)).
	AddBinding(NewTask, key.NewBinding(
		key.WithKeys("n", "a"),
		key.WithHelp("n/a", "new task"),
	)).
	AddBinding(EditTask, key.NewBinding(
		key.WithKeys("e"),
		key.WithHelp("e", "edit task"),
	)).
	AddBinding(IncreasePriority, key.NewBinding(
		key.WithKeys("+"),
		key.WithHelp("+", "increase priority"),
	)).
	AddBinding(DecreasePriority, key.NewBinding(
		key.WithKeys("-"),
		key.WithHelp("-", "decrease priority"),
	)).
	AddBinding(NewSubtask, key.NewBinding(
		key.WithKeys("s"),
		key.WithHelp("s", "new subtask"),
	)).
	AddBinding(NestTask, key.NewBinding(
		key.WithKeys("tab"),
		key.WithHelp("tab", "nest under the task above"),
	)).
	AddBinding(UnnestTask, key.NewBinding(
		key.WithKeys("shift+tab"),
		key.WithHelp("shift+tab", "unnest a level"),
	)).
	AddBinding(ToggleFold, key.NewBinding(
		key.WithKeys(" "),
		key.WithHelp("space", "fold/unfold subtasks"),
	))

// Model constructs the TUI model rooted at ctx, backed by repo for all
// mutating actions and context lookups. Diagnostics go to logger; a
// nil logger discards them. The TUI owns the terminal, so it never
// logs to stdout or stderr.
func Model(repo domain.Repository, ctx *domain.Context, opts Options) model {
	logger := opts.Logger
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	theme := opts.Theme
	if theme == (Theme{}) {
		theme = themes[DefaultThemeName]
	}
	st := newStyles(theme)

	// Names-only view of the contexts; the tab strip only renders Name.
	// Tasks for each tab are loaded on demand when the user switches to it.
	contexts, _ := contextTabs(repo)

	selected := slices.IndexFunc(contexts, func(c *domain.Context) bool {
		return c.Equals(ctx)
	})
	// bug_006: On a fresh install the user opens the TUI before any
	// data files exist. ctx is the default "todo" context, but the
	// `contexts` slice contains only the synthetic "done" tab, so
	// IndexFunc returns -1. Pressing 'h' would then index
	// m.contexts[-1] in PreviousContext and panic. Clamp to 0 so the
	// initial tab strip always has a valid selection.
	if selected < 0 {
		selected = 0
	}

	ti := textinput.New()
	ti.PromptStyle = lipgloss.NewStyle().Foreground(theme.Accent).Bold(true)
	ti.TextStyle = lipgloss.NewStyle().Foreground(theme.Background).Background(theme.Foreground)
	ti.PlaceholderStyle = ti.TextStyle.Foreground(theme.Muted)
	ti.ShowSuggestions = true // tag completion; see refreshSuggestions

	m := model{
		repo:          repo,
		context:       ctx,
		list:          newTaskList(st),
		contexts:      contexts,
		contextCursor: selected,
		keys:          controller,
		textInput:     ti,
		logger:        logger,
		styles:        st,
		updateNotice:  opts.UpdateNotice,
		now:           time.Now,
		datesWarned:   map[string]bool{},
		folded:        map[string]bool{},
	}
	m.showTasks(-1)
	m.noteDateWarnings()
	m.seen = m.look()
	return m
}

// Init waits for the update check in the background, if there is one,
// and starts watching the file shown, if it has one (watch.go).
func (m model) Init() tea.Cmd {
	var cmds []tea.Cmd
	if notice := m.updateNotice; notice != nil {
		cmds = append(cmds, func() tea.Msg {
			if s := notice(); s != "" {
				return updateNoticeMsg(s)
			}
			return nil
		})
	}
	if m.seen.path != "" {
		cmds = append(cmds, watchTick())
	}
	return tea.Batch(cmds...)
}

// Update handles a message, notes the date warnings of a list it
// (re)loaded, then sizes the list to the space left between the
// header and the widgets below it.
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	next, cmd := m.update(msg)
	if nm, ok := next.(model); ok {
		nm.noteDateWarnings()
		nm.layout()
		return nm, cmd
	}
	return next, cmd
}

// noteDateWarnings puts the date warnings (Task.DateWarnings) and the
// broken links of subtasks (domain.LinkProblem) of the list on show on
// the status line when it has been loaded since the last look: the
// first, with a count of the rest. Each line's warning is shown once a
// session, by list, task text and message, so reloading a list, sorting
// it or changing a task's priority doesn't repeat it. It runs after an
// action, so it adds to anything the action said rather than being
// overwritten by it.
func (m *model) noteDateWarnings() {
	if m.context == nil || m.context == m.datesChecked {
		return
	}
	m.datesChecked = m.context
	links := map[int][]string{}
	for _, p := range m.tree().Problems {
		links[p.Index] = append(links[p.Index], p.Message)
	}
	var fresh []string
	allDates := true
	for i, task := range m.context.Tasks {
		dates := task.DateWarnings()
		if len(links[i]) > 0 {
			allDates = false
		}
		for _, w := range append(dates, links[i]...) {
			key := m.context.Name + "\n" + task.Entry() + "\n" + w
			if m.datesWarned[key] {
				continue
			}
			m.datesWarned[key] = true
			if m.context.Name != domain.DoneContextName { // the done tab shows no task numbers
				w = fmt.Sprintf("Task %d: %s", i, w)
			}
			fresh = append(fresh, w)
		}
	}
	if len(fresh) == 0 {
		return
	}
	note := fresh[0]
	kind := "date warning"
	if !allDates {
		kind = "warning"
	}
	switch more := len(fresh) - 1; {
	case more == 1:
		note += " (and 1 more " + kind + " in this list)"
	case more > 1:
		note += fmt.Sprintf(" (and %d more %ss in this list)", more, kind)
	}
	note += "."
	if m.status != "" {
		note = m.status + " " + note
	}
	m.status = note
}

func (m model) update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil

	case editorFinishedMsg:
		return editorFinished(m, msg)

	case watchMsg:
		return m.watched()

	case updateNoticeMsg:
		m.logger.Info("update available", "notice", string(msg))
		if m.asking != nil {
			// The question stays on screen while the next key answers
			// it; the notice waits for the answer.
			m.notice = string(msg)
			return m, nil
		}
		m.status = string(msg)
		return m, nil

	case tea.KeyMsg:
		// A status message lasts until the user does something else.
		m.status = ""
		if m.asking != nil {
			next, cmd := answer(m, msg)
			if nm, ok := next.(model); ok && nm.notice != "" {
				nm.status = strings.TrimSpace(nm.status + " " + nm.notice)
				nm.notice = ""
				return nm, cmd
			}
			return next, cmd
		}
		switch {
		case m.textInput.Focused():
			switch msg.Type {
			case tea.KeyEnter:
				switch m.input {
				case inputEdit:
					return ReplaceTask.Act(m)
				case inputContext:
					return CreateContext.Act(m)
				case inputMove:
					return MoveToContext.Act(m)
				case inputCommand:
					return RunCommand.Act(m)
				}
				return AddTask.Act(m)
			case tea.KeyEsc:
				return CancelNewTask.Act(m)
			case tea.KeyCtrlC:
				return m, tea.Quit
			}
			var cmd tea.Cmd
			m.textInput, cmd = m.textInput.Update(msg)
			m.refreshSuggestions()
			return m, cmd
		case m.list.SettingFilter():
			// Typing a search: every key goes to the search box.
			if msg.Type == tea.KeyCtrlC {
				return m, tea.Quit
			}
			return m.updateList(msg)
		case listOwns(msg, m.list.KeyMap), msg.Type == tea.KeyEsc && m.list.IsFiltered():
			// Moving, paging, opening a search, and Esc clearing one.
			return m.updateList(msg)
		case msg.Type == tea.KeyRunes && !msg.Alt && !msg.Paste && len(msg.Runes) > 1 && msg.Runes[0] == ':':
			// Bubble Tea can deliver the colon and the start of the
			// command in a single key message.
			m.openInput(inputCommand, string(msg.Runes[1:]), -1)
			return m, tea.ClearScreen
		}
		return m.keys.GetAction(msg).Act(m)
	}

	// Everything else (search results, the search box's cursor blink,
	// ...) belongs to the list.
	return m.updateList(msg)
}

// updateList passes a message to the list and keeps the search title
// line current.
func (m model) updateList(msg tea.Msg) (tea.Model, tea.Cmd) {
	selected, wasSearching := -1, m.list.FilterState() != list.Unfiltered
	if it, ok := m.selectedTask(); ok {
		selected = it.index
	}
	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	if searching := m.list.FilterState() != list.Unfiltered; searching != wasSearching && len(m.folded) > 0 {
		// A search looks through folded tasks too; when it ends, the
		// list folds again, still on the task it was on.
		if searching {
			selected = -1 // the list starts a search at the top
		} else {
			m.unfoldTo(selected)
		}
		m.showTasks(selected)
	}
	m.syncSearchTitle()
	return m, cmd
}

// layout gives the list the height the other parts leave. Update and
// View both call it, so the list pages by what is on screen.
func (m *model) layout() {
	m.textInput.Width = max(10, m.width-lipgloss.Width(m.textInput.Prompt)-1)
	used := 0
	for _, part := range m.chrome() {
		used += lipgloss.Height(part)
	}
	m.list.SetSize(m.width, max(1, m.height-used))
}

// chrome is everything on screen except the task list, in no
// particular order: the header, the footer, and the task input and
// status line when they're showing.
func (m model) chrome() []string {
	parts := []string{m.headerView(), m.footerView()}
	for _, w := range []string{m.inputView(), m.statusView()} {
		if w != "" {
			parts = append(parts, w)
		}
	}
	return parts
}

func (m model) View() string {
	m.layout()
	parts := []string{
		m.headerView(),
		lipgloss.NewStyle().Width(m.width).Height(m.list.Height()).Render(m.list.View()),
	}
	for _, w := range []string{m.inputView(), m.statusView()} {
		if w != "" {
			parts = append(parts, w)
		}
	}
	parts = append(parts, m.footerView())
	return lipgloss.JoinVertical(lipgloss.Top, parts...)
}

func (m model) headerView() string {
	theme := m.styles.theme
	baseStyle := lipgloss.NewStyle()

	menuitem := baseStyle.Padding(0, 2).Align(lipgloss.Center)

	done := baseStyle.
		Inherit(menuitem).
		Padding(0, 2).
		Background(theme.Foreground).
		Foreground(theme.Background)

	menustr := ""
	for i, context := range m.contexts {
		itemStyle := menuitem
		if context.Name == "done" {
			itemStyle = done
		}
		if i == m.contextCursor {
			itemStyle = m.styles.selected(itemStyle)
		}

		menustr += itemStyle.Render(context.Name)

	}

	title := baseStyle.
		Align(lipgloss.Left).
		Foreground(theme.Foreground).
		Width(m.width / 2).
		Render("htt")

	menu := baseStyle.
		Align(lipgloss.Right).
		Width(m.width / 2).
		Render(menustr)

	return baseStyle.
		Align(lipgloss.Right).
		Border(lipgloss.NormalBorder(), false, false, true, false).
		BorderForeground(theme.Muted).
		Width(m.width).
		Render(title + menu)
}

func (m model) footerView() string {
	helpMenu := help.New()
	helpMenu.ShowAll = m.showHelp
	helpMenu.Styles = help.Styles{
		ShortKey:       m.styles.helpKey,
		ShortDesc:      m.styles.helpDesc,
		ShortSeparator: m.styles.helpSep,
		Ellipsis:       m.styles.helpSep,
		FullKey:        m.styles.helpKey,
		FullDesc:       m.styles.helpDesc,
		FullSeparator:  m.styles.helpSep,
	}

	var keys help.KeyMap = m.keys
	switch {
	case m.asking != nil:
		keys = questionKeys{}
	case m.input == inputContext:
		keys = contextInputKeys{}
	case m.input == inputMove:
		keys = moveInputKeys{}
	case m.input == inputCommand:
		keys = commandInputKeys{}
	case m.input != inputClosed:
		keys = inputKeys{}
	}
	return lipgloss.NewStyle().
		Align(lipgloss.Center).
		Width(m.width).
		Border(lipgloss.NormalBorder(), true, false, false, false).
		BorderForeground(m.styles.theme.Muted).
		Render(helpMenu.View(keys))
}

func (m model) statusView() string {
	if m.status == "" {
		return ""
	}
	return m.styles.status.Width(m.width).Render(m.status)
}
