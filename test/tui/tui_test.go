package tui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

func TestTUI_RendersSeededTasks(t *testing.T) {
	e := newTUIEnv(t)
	e.seedContext("todo", "buy milk", "ship feature")
	e.start("todo")

	v := e.view()
	assertViewContains(t, v, "buy milk")
	assertViewContains(t, v, "ship feature")
}

func TestTUI_RendersEmptyContext(t *testing.T) {
	e := newTUIEnv(t)
	e.seedContext("todo")
	e.start("todo")

	v := e.view()
	// No task rows, but the chrome (header/footer) should still render.
	assertViewContains(t, v, "htt")
	assertViewNotContains(t, v, "buy milk")
}

func TestTUI_NavigateDownMovesCursor(t *testing.T) {
	e := newTUIEnv(t)
	e.seedContext("todo", "first", "second", "third")
	e.start("todo")

	before := e.view()
	beforeFirstIdx := strings.Index(before, "first")
	beforeCursorIdx := strings.Index(before, ">")
	if beforeCursorIdx == -1 || beforeFirstIdx == -1 || beforeCursorIdx > beforeFirstIdx {
		t.Fatalf("expected cursor before 'first' initially; view:\n%s", before)
	}

	e.press('j')
	after := e.view()
	afterFirstIdx := strings.Index(after, "first")
	afterSecondIdx := strings.Index(after, "second")
	afterCursorIdx := strings.Index(after, ">")
	if afterCursorIdx == -1 || afterCursorIdx < afterFirstIdx || afterCursorIdx > afterSecondIdx {
		t.Errorf("expected cursor between 'first' and 'second' after j; view:\n%s", after)
	}
}

func TestTUI_NavigateUpClampsAtTop(t *testing.T) {
	e := newTUIEnv(t)
	e.seedContext("todo", "alpha", "beta")
	e.start("todo")

	e.press('k')
	v := e.view()
	alphaIdx := strings.Index(v, "alpha")
	cursorIdx := strings.Index(v, ">")
	if cursorIdx == -1 || cursorIdx > alphaIdx {
		t.Errorf("cursor should stay at top after k, got:\n%s", v)
	}
}

func TestTUI_AddTask_WritesToContextFile(t *testing.T) {
	e := newTUIEnv(t)
	e.seedContext("todo")
	e.start("todo")

	e.press('n')
	e.type_("buy bread")
	e.pressKey(tea.KeyEnter)

	// Context.AddTask stamps a creation date; the on-disk Raw is
	// "<today> buy bread", not the bare entry text.
	want := time.Now().Format("2006-01-02") + " buy bread\n"
	if got := e.readData("todo.txt"); got != want {
		t.Errorf("todo.txt = %q, want %q", got, want)
	}

	assertViewContains(t, e.view(), "buy bread")
}

func TestTUI_EditTask_RewritesItsLineInTheFile(t *testing.T) {
	e := newTUIEnv(t)
	e.seedContext("todo", "alpha", "beta", "gamma")
	e.start("todo")

	e.press('j')
	e.press('e')
	e.type_(" +garden due:2026-06-01")
	e.pressKey(tea.KeyEnter)

	if got := e.readData("todo.txt"); got != "alpha\nbeta +garden due:2026-06-01\ngamma\n" {
		t.Errorf("todo.txt = %q, want beta edited in place", got)
	}
	assertViewContains(t, e.view(), "beta +garden due:2026-06-01")
}

func TestTUI_LoweringToNoPriorityKeepsTheTaskOpen(t *testing.T) {
	// "x foo" would read as done; the date in front keeps x as text.
	e := newTUIEnv(t)
	e.seedContext("todo", "(C) x foo")
	e.start("todo")

	e.press('-')

	want := time.Now().Format("2006-01-02") + " x foo\n"
	if got := e.readData("todo.txt"); got != want {
		t.Errorf("todo.txt = %q, want %q", got, want)
	}
	assertViewContains(t, e.view(), `Added today's date, so "x" stays part of the task.`)
}

func TestTUI_AddEmptyTask_DoesNotWrite(t *testing.T) {
	e := newTUIEnv(t)
	e.seedContext("todo", "existing")
	e.start("todo")

	e.press('n')
	e.pressKey(tea.KeyEnter)

	if got := e.readData("todo.txt"); got != "existing\n" {
		t.Errorf("todo.txt should be unchanged, got %q", got)
	}
}

func TestTUI_CancelNewTask_DoesNotWrite(t *testing.T) {
	e := newTUIEnv(t)
	e.seedContext("todo", "existing")
	e.start("todo")

	e.press('n')
	e.type_("draft")
	e.pressKey(tea.KeyEsc)

	if got := e.readData("todo.txt"); got != "existing\n" {
		t.Errorf("todo.txt should be unchanged, got %q", got)
	}
	assertViewNotContains(t, e.view(), "draft")
}

func TestTUI_Delete_RemovesTask(t *testing.T) {
	e := newTUIEnv(t)
	e.seedContext("todo", "keep this", "delete this")
	e.start("todo")

	e.press('j')
	e.press('d')

	if got := e.readData("todo.txt"); got != "keep this\n" {
		t.Errorf("todo.txt = %q, want %q", got, "keep this\n")
	}
	assertViewNotContains(t, e.view(), "delete this")
}

func TestTUI_Complete_MovesTaskToDone(t *testing.T) {
	e := newTUIEnv(t)
	e.seedContext("todo", "make tea")
	e.start("todo")

	e.press('x')

	if got := e.readData("todo.txt"); got != "" {
		t.Errorf("todo.txt should be empty after complete, got %q", got)
	}
	done := e.readData("done.txt")
	if !strings.Contains(done, "make tea") {
		t.Errorf("done.txt should contain completed task, got %q", done)
	}
	if !strings.HasPrefix(done, "x ") {
		t.Errorf("done.txt entry should start with 'x ', got %q", done)
	}
}

func TestTUI_IncreasePriority_UpdatesFile(t *testing.T) {
	e := newTUIEnv(t)
	e.seedContext("todo", "(C) something")
	e.start("todo")

	e.press('+')

	if got := e.readData("todo.txt"); !strings.Contains(got, "(B) something") {
		t.Errorf("todo.txt should contain (B) something, got %q", got)
	}
}

func TestTUI_DecreasePriority_UpdatesFile(t *testing.T) {
	e := newTUIEnv(t)
	e.seedContext("todo", "(A) something")
	e.start("todo")

	e.press('-')

	if got := e.readData("todo.txt"); !strings.Contains(got, "(B) something") {
		t.Errorf("todo.txt should contain (B) something, got %q", got)
	}
}

func TestTUI_NextContext_SwitchesCurrent(t *testing.T) {
	e := newTUIEnv(t)
	e.seedContext("todo", "in todo")
	e.seedContext("work", "in work")
	e.seedCurrentContext("todo")
	e.start("todo")

	// Before: cursor on "todo" tab. Press l to advance to next context.
	e.press('l')

	got := e.readData("current-context")
	if got == "todo" {
		t.Errorf("current-context should have changed from 'todo', got %q", got)
	}
}

func TestTUI_NewContext_MakesItsFileAndSwitchesToIt(t *testing.T) {
	e := newTUIEnv(t)
	e.seedContext("todo", "in todo")
	e.seedCurrentContext("todo")
	e.start("todo")

	e.press('c')
	e.type_("garden plot")
	assertViewContains(t, e.view(), "will be garden_plot")
	e.pressKey(tea.KeyEnter)

	if got := e.readData("garden_plot.txt"); got != "" {
		t.Errorf("garden_plot.txt = %q, want it empty", got)
	}
	if got := e.readData("current-context"); got != "garden_plot" {
		t.Errorf("current-context = %q, want garden_plot", got)
	}
	v := e.view()
	assertViewContains(t, v, "Created context garden_plot.")
	assertViewNotContains(t, v, "in todo")
}

// m, part of a context's name, Tab, Enter: the task and its subtask go
// to that context, under the name it's stored by; the TUI stays on its
// tab, the pointer with it.
func TestTUI_Move_TakesTheTaskAndItsSubtaskToAnotherContext(t *testing.T) {
	e := newTUIEnv(t)
	e.seedContext("todo", "Plan id:1", "Write p:1", "Other")
	e.seedContext("work", "in work")
	e.seedCurrentContext("todo")
	e.start("todo")

	e.press('m')
	assertViewContains(t, e.view(), "contexts: work, done, archive")
	e.type_("Wo")
	assertViewContains(t, e.view(), "new context Wo")
	e.pressKey(tea.KeyTab)
	v := e.view()
	assertViewContains(t, v, "Move to > Work")
	assertViewContains(t, v, "will be work")
	e.pressKey(tea.KeyEnter)

	if got := e.readData("todo.txt"); got != "Other\n" {
		t.Errorf("todo.txt = %q", got)
	}
	if got := e.readData("work.txt"); got != "in work\nPlan id:1\nWrite p:1\n" {
		t.Errorf("work.txt = %q", got)
	}
	if got := e.readData("current-context"); got != "todo" {
		t.Errorf("current-context = %q, want todo", got)
	}
	v = e.view()
	assertViewContains(t, v, `Moved "Plan" and 1 subtask to work.`)
	assertViewContains(t, v, ">    0 Other")
	assertViewNotContains(t, v, "Write")
}

func TestTUI_DateWarningsGoOnTheStatusLineOncePerSession(t *testing.T) {
	// A line with a date htt can't read loads like any other. The TUI
	// owns the terminal, so it says so on the status line, never on
	// stdout or stderr: once per line per session, when the list it's
	// in is shown or reloaded.
	e := newTUIEnv(t)
	e.seedContext("todo", "fine task", "2026-13-45 call the bank", "pay rent due:friday")
	e.seedContext("work", "ship it")
	e.seedCurrentContext("todo")

	written := terminalOutput(t, func() {
		e.start("todo")
		v := e.view()
		assertViewContains(t, v, "2026-13-45 call the bank")
		assertViewContains(t, v, "Task 1: 2026-13-45 isn't a real date, so it's text (and 1 more date warning in this list).")

		// A key clears it, and showing the list again doesn't repeat
		// it, nor does changing the task.
		e.press('l')
		assertViewNotContains(t, e.view(), "isn't")
		e.press('h')
		assertViewNotContains(t, e.view(), "isn't")
		e.press('j')
		e.press('+')
		assertViewContains(t, e.view(), "(C) 2026-13-45 call the bank")
		assertViewNotContains(t, e.view(), "isn't")

		// A new line with a bad date gets its own.
		e.press('n')
		e.type_("dentist 2026-5-3")
		e.pressKey(tea.KeyEnter)
		assertViewContains(t, e.view(), "Task 3: 2026-5-3 isn't written YYYY-MM-DD (2026-05-03), so it's text.")
	})
	if written != "" {
		t.Errorf("the TUI wrote to the terminal directly:\n%s", written)
	}
}

func TestTUI_Quit_EmitsTeaQuit(t *testing.T) {
	e := newTUIEnv(t)
	e.seedContext("todo", "x")
	e.start("todo")

	_, cmd := e.model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	if cmd == nil {
		t.Fatal("expected non-nil cmd from quit")
	}
	msg := cmd()
	if _, ok := msg.(tea.QuitMsg); !ok {
		t.Errorf("expected tea.QuitMsg, got %T", msg)
	}
}
