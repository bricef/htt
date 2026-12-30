package tui

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/cursor"
	tea "github.com/charmbracelet/bubbletea"
)

// command opens the command line, types text and presses Enter.
func command(t *testing.T, m model, text string) model {
	t.Helper()
	m = send(t, m, keyPress(":"))
	if !m.textInput.Focused() || m.textInput.Prompt != ":" {
		t.Fatal(": didn't open the command line")
	}
	return send(t, m, append(typed(text), enter)...)
}

func TestCommand_GoesToTheNumberInTheCurrentTab(t *testing.T) {
	var tasks []string
	for i := range 104 {
		tasks = append(tasks, fmt.Sprintf("task %d", i))
	}
	m := contextsModel(t, map[string][]string{"todo": {"elsewhere"}, "work": tasks}, "todo")
	m = send(t, m, keyPress("l"))
	m = command(t, m, " 102 ")
	wantOn(t, m, "work")
	viewHas(t, m, ">  102 task 102")
	if m.input != inputClosed || m.textInput.Focused() || m.status != "" {
		t.Errorf("after :102, input %v, status %q", m.input, m.status)
	}
	m = command(t, m, "0")
	viewHas(t, m, ">    0 task 0")
	if got := lines(t, m, "work"); !slices.Equal(got, tasks) {
		t.Errorf("the command changed the list: %q", got)
	}
}

func TestCommand_ColonAndNumberInOneKeyMessage(t *testing.T) {
	m := contextsModel(t, map[string][]string{"todo": launch}, "todo")
	m = send(t, m, keyPress(":2"))
	if m.input != inputCommand || m.textInput.Value() != "2" || selected(t, m) != launch[0] {
		t.Fatalf("before Enter: input %v, text %q, selected %q", m.input, m.textInput.Value(), selected(t, m))
	}
	m = send(t, m, enter)
	if m.input != inputClosed || selected(t, m) != launch[2] {
		t.Errorf("after Enter: input %v, selected %q", m.input, selected(t, m))
	}
}

func TestCommand_LeavesPastesAltKeysAndOtherInputsAlone(t *testing.T) {
	m := contextsModel(t, map[string][]string{"todo": launch}, "todo")
	paste, alt := keyPress(":2"), keyPress(":2")
	paste.Paste, alt.Alt = true, true
	m = send(t, m, paste, alt)
	if m.input != inputClosed {
		t.Fatal("a paste or an alt key opened the command line")
	}
	m = send(t, m, keyPress("n"), keyPress(":2"))
	if m.input != inputAdd || m.textInput.Value() != ":2" {
		t.Errorf("new task: input %v, text %q", m.input, m.textInput.Value())
	}
	m = send(t, m, esc, keyPress("/"), keyPress(":2"))
	if !m.list.SettingFilter() || m.list.FilterValue() != ":2" {
		t.Errorf("search: input %v, text %q", m.input, m.list.FilterValue())
	}
}

func TestCommand_UnfoldsTheParentsOfTheTask(t *testing.T) {
	m := contextsModel(t, map[string][]string{"todo": launch}, "todo")
	m = send(t, selectRow(t, m, 2), space, keyPress("g"), space) // fold Book, then Plan
	m = command(t, m, "4")                                       // still 4, though it's on the second row
	viewHas(t, m, ">    4 Pack the van")
	viewHas(t, m, "(3 folded)")
	m = command(t, m, "3")
	viewHas(t, m, ">    3     Call three venues")
}

func TestCommand_ClearsOnlyASearchThatHidesTheTask(t *testing.T) {
	m := contextsModel(t, map[string][]string{"todo": launch}, "todo")
	m.list.FilterInput.Cursor.SetMode(cursor.CursorStatic)
	m = send(t, m, space) // fold Plan
	m = search(t, m, "venue")
	m = command(t, m, "3") // the second match
	viewHas(t, m, ">    3 Call three venues")
	if !m.list.IsFiltered() || m.list.FilterValue() != "venue" || m.status != "" {
		t.Fatalf("search %q, status %q", m.list.FilterValue(), m.status)
	}
	m = command(t, m, "1") // hidden by the search
	viewHas(t, m, ">    1   Write the announcement")
	if m.list.IsFiltered() || m.list.Title != "" || !strings.Contains(m.status, "search") {
		t.Errorf("search title %q, status %q", m.list.Title, m.status)
	}
}

func TestCommand_StaysOpenForACorrection(t *testing.T) {
	for _, tc := range []struct{ typed, want string }{
		{" 102 ", "no task 102 in work (0–1)"},
		{"99999999999999999999", "no task 99999999999999999999 in work (0–1)"},
		{"foo", "unknown command: foo"},
		{"1x", "unknown command: 1x"},
	} {
		m := contextsModel(t, map[string][]string{"work": {"first", "last"}}, "work")
		m = command(t, m, tc.typed)
		if m.status != tc.want || !m.textInput.Focused() || m.textInput.Value() != tc.typed || selected(t, m) != "first" {
			t.Errorf("%q: status %q, input %q, selected %q", tc.typed, m.status, m.textInput.Value(), selected(t, m))
		}
		m = send(t, m, tea.KeyMsg{Type: tea.KeyCtrlU}, keyPress("1"), enter)
		if m.input != inputClosed || m.status != "" || selected(t, m) != "last" {
			t.Errorf("corrected %q: status %q, selected %q", tc.typed, m.status, selected(t, m))
		}
	}
}

func TestCommand_EmptyList(t *testing.T) {
	m := contextsModel(t, map[string][]string{"work": {}}, "work")
	m = command(t, m, "0")
	if m.status != "no task 0 in work (empty)" || !m.textInput.Focused() {
		t.Errorf("empty list: status %q, focused %v", m.status, m.textInput.Focused())
	}
}

func TestCommand_HelpAndCancel(t *testing.T) {
	m := contextsModel(t, map[string][]string{"todo": launch}, "todo")
	m.list.FilterInput.Cursor.SetMode(cursor.CursorStatic)
	m = search(t, m, "venue")
	m = send(t, m, keyPress("?"))
	viewHas(t, m, "command mode")
	m = send(t, m, keyPress(":"), keyPress("1"))
	viewHas(t, m, ":1")
	viewHas(t, m, "run")
	viewHas(t, m, "cancel")
	if strings.Contains(stripANSIForTest(m.inputView()), "saves as") {
		t.Error("a command shouldn't preview a new task")
	}
	next, cmd := m.Update(esc)
	m = asModel(t, next)
	if isQuit(cmd) || m.input != inputClosed || m.textInput.Focused() {
		t.Fatal("esc should just close the command line")
	}
	for _, text := range []string{"", "  "} {
		m = command(t, m, text)
		if m.input != inputClosed || m.status != "" || !m.list.IsFiltered() || selected(t, m) != launch[2] {
			t.Errorf("after %q: input %v, status %q, search %q, selected %q", text, m.input, m.status, m.list.FilterValue(), selected(t, m))
		}
	}
}
