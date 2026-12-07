package tui

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/bricef/htt/internal/domain"
	"github.com/bricef/htt/internal/storage"
	tea "github.com/charmbracelet/bubbletea"
)

// m moves the selected task, with its subtasks, to another context:
// named as c names contexts (domain.ContextTarget), found again by its
// line when Enter is pressed.

// moveTo presses m, types name and presses Enter.
func moveTo(t *testing.T, m model, name string) (model, tea.Cmd) {
	t.Helper()
	m = send(t, m, keyPress("m"))
	if m.input != inputMove {
		t.Fatalf("m didn't open the input for a context to move to")
	}
	m = send(t, m, typed(name)...)
	next, cmd := m.Update(enter)
	return asModel(t, next), cmd
}

// The task and its subtasks leave the tab and arrive at the end of the
// target's file, top-level there; the TUI stays on its tab, the pointer
// where it was, the selection on the task that took the moved one's
// place.
func TestMove_TakesTheTaskAndItsSubtasksToTheContext(t *testing.T) {
	m := contextsModel(t, map[string][]string{"todo": launch, "work": {"in work"}}, "todo")
	m = selectRow(t, m, 2) // Book the venue, with Call three venues

	m, cmd := moveTo(t, m, "work")

	if isQuit(cmd) {
		t.Fatal("the TUI quit")
	}
	if got := lines(t, m, "todo"); !slices.Equal(got, []string{launch[0], launch[1], launch[4]}) {
		t.Errorf("todo = %q", got)
	}
	if got := lines(t, m, "work"); !slices.Equal(got, []string{"in work", "Book the venue id:2", "Call three venues p:2"}) {
		t.Errorf("work = %q", got)
	}
	wantOn(t, m, "todo")
	wantRows(t, "the list", m,
		"     0 (A) Plan the launch +work id:1",
		"     1   Write the announcement p:1 +work",
		">    2 Pack the van")
	if got := pointer(t, m); got != "todo" {
		t.Errorf("current = %s", got)
	}
	if m.input != inputClosed || m.textInput.Focused() {
		t.Errorf("the input is still open")
	}
	if m.status != `Moved "Book the venue" and 1 subtask to work.` {
		t.Errorf("status %q", m.status)
	}
	if got := tabNames(m); !slices.Equal(got, []string{"todo", "work", "done"}) {
		t.Errorf("tabs = %q", got)
	}
	// The TUI's own write isn't taken for a change on the next look.
	if !m.look().same(m.seen) {
		t.Errorf("the TUI's look is behind its own write")
	}
}

// Moving the last task leaves the selection on the task now last; a
// task alone moves and the status line says so without subtasks; a
// long task is shortened there.
func TestMove_TheSelectionAndTheStatusLine(t *testing.T) {
	t.Run("the last task", func(t *testing.T) {
		m := contextsModel(t, map[string][]string{"todo": launch}, "todo")
		m = selectRow(t, m, 4) // Pack the van

		m, _ = moveTo(t, m, "work")

		if got := selected(t, m); got != launch[3] {
			t.Errorf("selected %q, want the task now last, %q", got, launch[3])
		}
		if m.status != `Moved "Pack the van" to work.` {
			t.Errorf("status %q", m.status)
		}
	})
	t.Run("a long task", func(t *testing.T) {
		long := "(B) 2026-05-01 Write the quarterly report for the board, with every figure checked twice +work id:7"
		m := contextsModel(t, map[string][]string{"todo": {long, "Other"}}, "todo")
		m = selectRow(t, m, 0)

		m, _ = moveTo(t, m, "work")

		if m.status != `Moved "Write the quarterly report for the boar…" to work.` {
			t.Errorf("status %q", m.status)
		}
		if got := selected(t, m); got != "Other" {
			t.Errorf("selected %q", got)
		}
	})
}

// A new name makes the context, stored as c stores it, and its tab
// appears; the TUI stays where it was.
func TestMove_ANewNameMakesTheContextAndItsTab(t *testing.T) {
	m := contextsModel(t, map[string][]string{"todo": {"first", "second"}}, "todo")

	m, _ = moveTo(t, m, "garden plot")

	if got := lines(t, m, "garden_plot"); !slices.Equal(got, []string{"first"}) {
		t.Errorf("garden_plot = %q", got)
	}
	if got := files(t, m); !slices.Equal(got, []string{"garden_plot", "todo"}) {
		t.Errorf("files = %q", got)
	}
	if got := tabNames(m); !slices.Equal(got, []string{"garden_plot", "todo", "done"}) {
		t.Errorf("tabs = %q", got)
	}
	wantOn(t, m, "todo")
	if got := pointer(t, m); got != "todo" {
		t.Errorf("current = %s", got)
	}
	if m.status != `Moved "first" to garden_plot.` {
		t.Errorf("status %q", m.status)
	}
	view := stripANSIForTest(m.View())
	if !regexp.MustCompile(`garden_plot +todo +done`).MatchString(view) {
		t.Errorf("view should show the new tab:\n%s", view)
	}
}

// Another case of a context there, or spaces around it, is that
// context: no file of another case is made (the directory's own names
// say so, not os.Stat, which on macOS and Windows finds work.txt by
// Work.txt).
func TestMove_AnotherCaseGoesIntoTheContextThere(t *testing.T) {
	for _, name := range []string{"Work", " WORK "} {
		t.Run(name, func(t *testing.T) {
			m := contextsModel(t, map[string][]string{"todo": {"first", "second"}, "work": {"in work"}}, "todo")

			m, _ = moveTo(t, m, name)

			if got := lines(t, m, "work"); !slices.Equal(got, []string{"in work", "first"}) {
				t.Errorf("work = %q", got)
			}
			if got := files(t, m); !slices.Equal(got, []string{"todo", "work"}) {
				t.Errorf("files = %q", got)
			}
			if m.status != `Moved "first" to work.` {
				t.Errorf("status %q", m.status)
			}
		})
	}
}

// From the done tab back to the context it was completed in: it links
// up again, its subtask there under it.
func TestMove_FromTheDoneTabBackLinksUp(t *testing.T) {
	m := contextsModel(t, map[string][]string{
		"todo": {"Write p:1", "Other"},
		"done": {"x 2026-01-02 Plan id:1 context:todo", "x 2026-01-03 Old context:todo"},
	}, "done")
	wantOn(t, m, "done")

	m, cmd := moveTo(t, m, "todo")

	if isQuit(cmd) {
		t.Fatal("the TUI quit")
	}
	// At the end of the top level, its subtask, top-level while its
	// parent was done, under it.
	if got := lines(t, m, "todo"); !slices.Equal(got, []string{"Other", "x 2026-01-02 Plan id:1 context:todo", "Write p:1"}) {
		t.Errorf("todo = %q", got)
	}
	if got := lines(t, m, "done"); !slices.Equal(got, []string{"x 2026-01-03 Old context:todo"}) {
		t.Errorf("done = %q", got)
	}
	wantOn(t, m, "done")
	if m.status != `Moved "Plan" to todo.` {
		t.Errorf("status %q", m.status)
	}
}

// The context the task is in, in any spelling, a name with no letter or
// digit, and a task that is only its link are refused: the status line
// says why, the input stays open with what was typed, and nothing
// changes.
func TestMove_Refusals(t *testing.T) {
	cases := []struct {
		on, typed string
		row       int
		want      string
	}{
		{"todo", "todo", 0, "The task is in todo already; pick another context."},
		{"todo", "TODO", 0, "The task is in todo already; pick another context."},
		{"todo", " Todo ", 0, "The task is in todo already; pick another context."},
		{"done", "Done", 0, "The task is in done already; pick another context."},
		{"todo", "!!!", 0, `"!!!" has no letter or digit (A-Z, a-z, 0-9) to name a context by.`},
		{"todo", "日本", 0, `"日本" has no letter or digit (A-Z, a-z, 0-9) to name a context by.`},
		{"todo", "work", 1, "The task has no text besides its link, which it would lose in another context."},
	}
	for _, c := range cases {
		t.Run(c.on+" "+c.typed, func(t *testing.T) {
			contexts := map[string][]string{
				"todo": {"Parent id:1", "p:1", "Other"},
				"done": {"x 2026-01-02 Plan context:todo"},
				"work": {"in work"},
			}
			m := contextsModel(t, contexts, c.on)
			m = selectRow(t, m, c.row)

			m, cmd := moveTo(t, m, c.typed)

			if isQuit(cmd) {
				t.Fatal("the TUI quit")
			}
			if m.status != c.want {
				t.Errorf("status %q, want %q", m.status, c.want)
			}
			if m.input != inputMove || !m.textInput.Focused() || m.textInput.Value() != c.typed {
				t.Errorf("input %v holding %q, want it open holding %q", m.input, m.textInput.Value(), c.typed)
			}
			for name, want := range contexts {
				if got := lines(t, m, name); !slices.Equal(got, want) {
					t.Errorf("%s = %q, want %q", name, got, want)
				}
			}
			if got := files(t, m); !slices.Equal(got, []string{"done", "todo", "work"}) {
				t.Errorf("files = %q", got)
			}
			wantOn(t, m, c.on)
		})
	}
}

// A task that is only its link can go to the archive, which takes lines
// as they are: after the refusal, the input is there to type it.
func TestMove_AfterARefusalTheInputTakesAnotherName(t *testing.T) {
	m := contextsModel(t, map[string][]string{"todo": {"Parent id:1", "p:1", "Other"}}, "todo")
	m = selectRow(t, m, 1)
	m, _ = moveTo(t, m, "work")
	m = send(t, m, tea.KeyMsg{Type: tea.KeyCtrlU})
	m = send(t, m, typed("archive")...)
	m = send(t, m, enter)

	if got := lines(t, m, "archive"); !slices.Equal(got, []string{"p:1"}) {
		t.Errorf("archive = %q", got)
	}
	if got := lines(t, m, "todo"); !slices.Equal(got, []string{"Parent id:1", "Other"}) {
		t.Errorf("todo = %q", got)
	}
	if m.input != inputClosed || m.status != `Moved "p:1" to archive.` {
		t.Errorf("input %v, status %q", m.input, m.status)
	}
}

// The other contexts are offered as completions, the one shown left
// out, done and the archive last; Tab completes, Ctrl-N steps to the
// next that matches. An empty input lists them on the line below.
func TestMove_TabCompletesTheOtherContexts(t *testing.T) {
	open := func() model {
		m := contextsModel(t, map[string][]string{"todo": {"first"}, "work": {"w"}, "weekly": {"w"}, "garden": {"g"}}, "todo")
		return send(t, m, keyPress("m"))
	}
	m := open()

	if got := m.textInput.AvailableSuggestions(); !slices.Equal(got, []string{"garden", "weekly", "work", "done", "archive"}) {
		t.Errorf("offered %q", got)
	}
	viewHas(t, m, "Move to > ")
	view := stripANSIForTest(m.View())
	if !regexp.MustCompile(`(?m)^  contexts: garden, weekly, work, done, archive *$`).MatchString(view) {
		t.Errorf("an empty input should list the contexts below it:\n%s", view)
	}

	for _, c := range []struct {
		keys []tea.Msg
		want string
	}{
		{append(typed("w"), tab), "weekly"},
		{append(typed("w"), ctrlN, tab), "work"},
		{append(typed("Ga"), tab), "Garden"},
		{append(typed("d"), tab), "done"},
		{append(typed("t"), tab), "t"}, // todo is shown: not offered
	} {
		m := send(t, open(), c.keys...)
		if got := m.textInput.Value(); got != c.want {
			t.Errorf("after %v: %q, want %q", c.keys, got, c.want)
		}
	}
}

// The line below the input says what Enter does with the name typed,
// when it's not a context there as typed: the name htt will store
// instead, the new context it will make, or, for done, that it
// completes the task.
func TestMove_PreviewsWhatEnterDoes(t *testing.T) {
	cases := map[string]string{
		"Work":        "will be work",
		"my list":     "will be my_list",
		"Done":        "completes the task, as x does",
		"garden":      "new context garden",
		"garden plot": "new context garden_plot",
		"Garden Plot": "new context Garden_Plot",
		"work":        "",
		"done":        "completes the task, as x does",
		"archive":     "", // htt's own, though it has no file yet
		"todo":        "", // refused on Enter, nothing to preview
		"TODO":        "",
		"!!!":         "",
	}
	for name, want := range cases {
		t.Run(name, func(t *testing.T) {
			m := contextsModel(t, map[string][]string{"todo": {"first"}, "work": {"w"}, "my_list": {"l"}, "done": {"x d"}}, "todo")
			m = send(t, m, keyPress("m"))
			m = send(t, m, typed(name)...)

			view := stripANSIForTest(m.View())
			if !strings.Contains(view, "Move to > "+name) {
				t.Errorf("the input should show %q:\n%s", name, view)
			}
			switch {
			case want != "" && !regexp.MustCompile(`(?m)^  `+regexp.QuoteMeta(want)+` *$`).MatchString(view):
				t.Errorf("the preview should say %q:\n%s", want, view)
			case want == "" && regexp.MustCompile(`will be|new context|contexts:`).MatchString(view):
				t.Errorf("nothing to preview, but:\n%s", view)
			}
		})
	}
}

// Esc closes the input, and so does Enter on an empty one: nothing
// changes.
func TestMove_EscAndAnEmptyInputDoNothing(t *testing.T) {
	for _, keys := range [][]tea.Msg{
		append(typed("work"), esc),
		{enter},
		append(typed("   "), enter),
	} {
		m := contextsModel(t, map[string][]string{"todo": {"first"}, "work": {"in work"}}, "todo")
		if m = send(t, m, keyPress("m")); m.input != inputMove || !m.textInput.Focused() {
			t.Fatalf("m didn't open the input")
		}
		m = send(t, m, keys...)

		if m.input != inputClosed || m.textInput.Focused() {
			t.Errorf("the input is still open")
		}
		if m.status != "" {
			t.Errorf("status %q", m.status)
		}
		if got := lines(t, m, "todo"); !slices.Equal(got, []string{"first"}) {
			t.Errorf("todo = %q", got)
		}
		if got := lines(t, m, "work"); !slices.Equal(got, []string{"in work"}) {
			t.Errorf("work = %q", got)
		}
		// The keys are the list's again.
		if m = send(t, m, keyPress("n")); m.input != inputAdd {
			t.Errorf("n didn't open the task input")
		}
	}
}

// With no task on show, m does nothing, as the other task keys do.
func TestMove_NoTaskSelectedDoesNothing(t *testing.T) {
	m := contextsModel(t, map[string][]string{"todo": {}, "work": {"in work"}}, "todo")
	m, buf := withLogBuffer(m)

	m = send(t, m, keyPress("m"))

	if m.input != inputClosed || m.status != "" {
		t.Errorf("input %v, status %q", m.input, m.status)
	}
	assertLogged(t, buf.String(), "level=WARN", "no task selected")
}

// Another htt busy with the files, or a data directory htt can't write:
// the status line says so, and the TUI and the input stay open with
// what was typed, to try again.
func TestMove_AFailureSaysSoAndStaysOpen(t *testing.T) {
	t.Run("busy", func(t *testing.T) {
		repo := storage.NewMemoryRepository()
		for name, raw := range map[string]string{"todo": "first", "work": "in work"} {
			if err := repo.Save(&domain.Context{Name: name, Tasks: []*domain.Task{mustTask(t, raw)}}); err != nil {
				t.Fatal(err)
			}
		}
		ctx, err := busy{repo}.Context("todo") // the list shown changes through busy
		if err != nil {
			t.Fatal(err)
		}
		m := Model(busy{repo}, ctx, Options{})
		m.width, m.height = 100, 30

		m, cmd := moveTo(t, m, "work")

		if isQuit(cmd) {
			t.Fatal("the TUI quit")
		}
		if m.status != "Another htt is busy with your files; try again." {
			t.Errorf("status %q", m.status)
		}
		if m.input != inputMove || m.textInput.Value() != "work" {
			t.Errorf("input %v holding %q", m.input, m.textInput.Value())
		}
		if got := stored(t, repo, "todo"); !slices.Equal(got, []string{"first"}) {
			t.Errorf("todo = %q", got)
		}
		if got := stored(t, repo, "work"); !slices.Equal(got, []string{"in work"}) {
			t.Errorf("work = %q", got)
		}
	})
	t.Run("read-only", func(t *testing.T) {
		if os.Geteuid() == 0 {
			t.Skip("root writes whatever the mode")
		}
		if runtime.GOOS == "windows" {
			t.Skip("Windows has no read-only directories")
		}
		m := contextsModel(t, map[string][]string{"todo": {"first"}, "work": {"in work"}}, "todo")
		dir := filepath.Dir(m.repo.ContextPath("todo"))
		if err := os.Remove(filepath.Join(dir, ".htt.lock")); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(dir, 0o555); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })

		m, cmd := moveTo(t, m, "work")

		if isQuit(cmd) {
			t.Fatal("the TUI quit")
		}
		if !strings.Contains(m.status, "permission denied") || !strings.HasSuffix(m.status, "Nothing was saved.") {
			t.Errorf("status %q, want it to say what failed", m.status)
		}
		if m.input != inputMove || m.textInput.Value() != "work" {
			t.Errorf("input %v holding %q", m.input, m.textInput.Value())
		}
		if got := lines(t, m, "todo"); !slices.Equal(got, []string{"first"}) {
			t.Errorf("todo = %q", got)
		}
		if got := lines(t, m, "work"); !slices.Equal(got, []string{"in work"}) {
			t.Errorf("work = %q", got)
		}
		wantOn(t, m, "todo")
	})
}

// While the input is open, another htt changes the file. A task moved
// in it (another sorted above it) is found by its line, and it moves,
// not the task now at its number, whether or not the watch has
// reloaded the list meanwhile. A task changed or removed is left alone:
// nothing moves, not the task now at its number either, and the status
// line says so. (elsewhere_test.go's tables run m with the rest.)
func TestMove_TheTaskChangedElsewhereWhileTheInputIsOpen(t *testing.T) {
	for _, reload := range []bool{false, true} {
		name := "unseen"
		if reload {
			name = "reloaded"
		}
		t.Run("moved, "+name, func(t *testing.T) {
			m := fileTreeModel(t, "Plan", "Book", "Pack")
			m = selectRow(t, m, 1)
			m = send(t, m, keyPress("m"))
			m = send(t, m, typed("work")...)
			if err := os.WriteFile(m.repo.ContextPath("todo"), []byte("(A) Zed\nPlan\nBook\nPack\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			if reload {
				m = look(t, m)
				if m.input != inputMove || m.editIndex != 2 {
					t.Fatalf("after the reload: input %v for task %d, want it on Book, now 2", m.input, m.editIndex)
				}
			}
			m = send(t, m, enter)

			if got := lines(t, m, "work"); !slices.Equal(got, []string{"Book"}) {
				t.Errorf("work = %q (status %q)", got, m.status)
			}
			if got := lines(t, m, "todo"); !slices.Equal(got, []string{"(A) Zed", "Plan", "Pack"}) {
				t.Errorf("todo = %q", got)
			}
		})
		t.Run("removed, "+name, func(t *testing.T) {
			m := fileTreeModel(t, "Plan", "Book", "Pack")
			m = selectRow(t, m, 1)
			m = send(t, m, keyPress("m"))
			m = send(t, m, typed("work")...)
			elsewhere(t, m, func(ctx *domain.Context) error {
				_, err := ctx.Delete("1") // Pack is task 1 now
				return err
			})
			if reload {
				m = look(t, m)
				viewHas(t, m, "Task 1 was changed or removed elsewhere; it can't be moved (esc cancels).")
				viewHas(t, m, "can't move: task 1 was changed or removed elsewhere")
			}
			m = send(t, m, enter)

			if got := lines(t, m, "todo"); !slices.Equal(got, []string{"Plan", "Pack"}) {
				t.Errorf("todo = %q", got)
			}
			if got := files(t, m); slices.Contains(got, "work") {
				t.Errorf("work was made: %q", lines(t, m, "work"))
			}
			if m.status != "Task 1 was changed or removed elsewhere; nothing was moved." {
				t.Errorf("status %q", m.status)
			}
			if m.input != inputClosed {
				t.Error("the input is still open")
			}
		})
	}
}

// The full keymap lists m; while the input is open, the help bar shows
// its keys.
func TestMove_TheHelpShowsItsKeys(t *testing.T) {
	m := contextsModel(t, map[string][]string{"todo": {"first"}}, "todo")
	m = send(t, m, keyPress("?"))
	if view := stripANSIForTest(m.View()); !regexp.MustCompile(`(^|\s)m\s+move to context`).MatchString(view) {
		t.Errorf("the full keymap should list m, move to context:\n%s", view)
	}

	m = send(t, m, keyPress("?"), keyPress("m"))
	view := stripANSIForTest(m.View())
	for _, want := range []string{"enter move", "esc cancel", "tab complete", "ctrl+n/p other contexts"} {
		if !strings.Contains(view, want) {
			t.Errorf("the help bar should show %q while typing a context:\n%s", want, view)
		}
	}
	if strings.Contains(view, "complete tag") {
		t.Errorf("a context's name has no tags to complete:\n%s", view)
	}
}
