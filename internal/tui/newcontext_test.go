package tui

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bricef/htt/internal/domain"
	"github.com/bricef/htt/internal/storage"
	"github.com/charmbracelet/bubbles/cursor"
	tea "github.com/charmbracelet/bubbletea"
)

// c makes a new context: its empty file, its tab, the pointer at it.

// contextsModel is a TUI over files holding contexts' lines, by name,
// in the context named on, its tabs those of the files.
func contextsModel(t *testing.T, contexts map[string][]string, on string) model {
	t.Helper()
	dir := t.TempDir()
	repo := storage.NewFileRepository(dir, dir)
	for name, raws := range contexts {
		ctx := &domain.Context{Name: name}
		for _, raw := range raws {
			ctx.Tasks = append(ctx.Tasks, mustTask(t, raw))
		}
		if err := repo.Save(ctx); err != nil {
			t.Fatal(err)
		}
	}
	return modelOn(t, repo, on)
}

// modelOn is a TUI over repo in the context named on, ready to type
// into: a steady cursor, a fixed clock, a 100x30 screen.
func modelOn(t *testing.T, repo domain.Repository, on string) model {
	t.Helper()
	if err := repo.SetCurrent(on); err != nil {
		t.Fatal(err)
	}
	ctx, err := repo.Context(on)
	if err != nil {
		t.Fatal(err)
	}
	m := Model(repo, ctx, Options{})
	m.now = func() time.Time { return listNow }
	m.textInput.Cursor.SetMode(cursor.CursorStatic)
	m.width, m.height = 100, 30
	m.layout()
	return m
}

// newContext presses c, types name and presses Enter.
func newContext(t *testing.T, m model, name string) (model, tea.Cmd) {
	t.Helper()
	m = send(t, m, keyPress("c"))
	m = send(t, m, typed(name)...)
	next, cmd := m.Update(enter)
	return asModel(t, next), cmd
}

func tabNames(m model) []string {
	var out []string
	for _, c := range m.contexts {
		out = append(out, c.Name)
	}
	return out
}

// files lists the data directory's context files, by name.
func files(t *testing.T, m model) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Dir(m.repo.ContextPath("todo")))
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range entries {
		if name, ok := strings.CutSuffix(e.Name(), ".txt"); ok {
			out = append(out, name)
		}
	}
	return out
}

func pointer(t *testing.T, m model) string {
	t.Helper()
	name, err := m.repo.CurrentContextName()
	if err != nil {
		t.Fatal(err)
	}
	return name
}

// wantOn checks the TUI shows the named context, on its tab.
func wantOn(t *testing.T, m model, name string) {
	t.Helper()
	if m.context.Name != name || m.contexts[m.contextCursor].Name != name {
		t.Errorf("the TUI shows %s on the %s tab, want %s", m.context.Name, m.contexts[m.contextCursor].Name, name)
	}
}

func TestNewContext_MakesItsFileAndTabAndPointsAtIt(t *testing.T) {
	m := contextsModel(t, map[string][]string{"todo": {"first"}, "work": {"in work"}}, "todo")

	m, cmd := newContext(t, m, "weekend hacks!")

	if isQuit(cmd) {
		t.Fatal("the TUI quit")
	}
	info, err := os.Stat(m.repo.ContextPath("weekend_hacks_"))
	if err != nil || info.Size() != 0 {
		t.Fatalf("weekend_hacks_.txt: %v, %v; want it there, empty", info, err)
	}
	if got := tabNames(m); !slices.Equal(got, []string{"todo", "weekend_hacks_", "work", "done"}) {
		t.Errorf("tabs = %q", got)
	}
	wantOn(t, m, "weekend_hacks_")
	if len(m.context.Tasks) != 0 || len(m.list.Items()) != 0 {
		t.Errorf("the new list shows %d tasks", len(m.list.Items()))
	}
	if got := pointer(t, m); got != "weekend_hacks_" {
		t.Errorf("current = %s", got)
	}
	if m.input != inputClosed {
		t.Errorf("the input is still open")
	}
	if m.status != "Created context weekend_hacks_." {
		t.Errorf("status %q", m.status)
	}
	view := stripANSIForTest(m.View())
	if !regexp.MustCompile(`todo +weekend_hacks_ +work +done`).MatchString(view) || !strings.Contains(view, "Created context weekend_hacks_.") {
		t.Errorf("view should show the new tab and say it was made:\n%s", view)
	}
	// The TUI watches the new file, and its next look doesn't take the
	// file made for a change.
	if m.seen.path != m.repo.ContextPath("weekend_hacks_") || m.seen.info == nil {
		t.Errorf("the TUI looks at %q (%v)", m.seen.path, m.seen.info)
	}
}

// A name that is a context switches to it, its file untouched: by its
// name, in another case of it (one file on macOS and Windows), or one
// another htt made since the TUI opened, which gets its tab.
func TestNewContext_AnExistingNameSwitchesToIt(t *testing.T) {
	for _, typed := range []string{"work", " work ", "Work"} {
		t.Run(typed, func(t *testing.T) {
			m := contextsModel(t, map[string][]string{"todo": {"first"}, "work": {"in work"}}, "todo")

			m, cmd := newContext(t, m, typed)

			if isQuit(cmd) {
				t.Fatal("the TUI quit")
			}
			if got := tabNames(m); !slices.Equal(got, []string{"todo", "work", "done"}) {
				t.Errorf("tabs = %q", got)
			}
			wantOn(t, m, "work")
			wantRows(t, "the list", m, ">    0 in work")
			if got := lines(t, m, "work"); !slices.Equal(got, []string{"in work"}) {
				t.Errorf("work = %q", got)
			}
			if got := files(t, m); !slices.Equal(got, []string{"todo", "work"}) {
				t.Errorf("files = %q", got)
			}
			if got := pointer(t, m); got != "work" {
				t.Errorf("current = %s", got)
			}
			if m.input != inputClosed || m.status != "work already exists; switched to it." {
				t.Errorf("input %v, status %q", m.input, m.status)
			}
		})
	}
	t.Run("made elsewhere", func(t *testing.T) {
		m := contextsModel(t, map[string][]string{"todo": {"first"}}, "todo")
		if err := m.repo.Save(&domain.Context{Name: "garden", Tasks: []*domain.Task{mustTask(t, "plant beans")}}); err != nil {
			t.Fatal(err)
		}

		m, _ = newContext(t, m, "garden")

		if got := tabNames(m); !slices.Equal(got, []string{"garden", "todo", "done"}) {
			t.Errorf("tabs = %q", got)
		}
		wantOn(t, m, "garden")
		if got := lines(t, m, "garden"); !slices.Equal(got, []string{"plant beans"}) {
			t.Errorf("garden = %q", got)
		}
		if m.status != "garden already exists; switched to it." {
			t.Errorf("status %q", m.status)
		}
	})
}

// done, archive, in any case, and a name with no letter or digit are
// refused: the status line says why, the input stays open with what
// was typed, and nothing changes.
func TestNewContext_RefusesHttsOwnAndNamesWithNoLetterOrDigit(t *testing.T) {
	cases := map[string]string{
		"done":      "done is htt's list of completed tasks; pick another name.",
		"Done":      "Done is done, htt's list of completed tasks; pick another name.",
		"archive":   "archive is htt's list of deleted tasks; pick another name.",
		" ARCHIVE ": "ARCHIVE is archive, htt's list of deleted tasks; pick another name.",
		"!!!":       `"!!!" has no letter or digit (A-Z, a-z, 0-9) to name a context by.`,
		"日本":        `"日本" has no letter or digit (A-Z, a-z, 0-9) to name a context by.`,
	}
	for typed, want := range cases {
		t.Run(typed, func(t *testing.T) {
			m := contextsModel(t, map[string][]string{"todo": {"first"}, "done": {"x finished"}}, "todo")

			m, cmd := newContext(t, m, typed)

			if isQuit(cmd) {
				t.Fatal("the TUI quit")
			}
			if m.status != want {
				t.Errorf("status %q, want %q", m.status, want)
			}
			if m.input != inputContext || m.textInput.Value() != typed {
				t.Errorf("input %v holding %q, want it open holding %q", m.input, m.textInput.Value(), typed)
			}
			if got := files(t, m); !slices.Equal(got, []string{"done", "todo"}) {
				t.Errorf("files = %q", got)
			}
			if got := lines(t, m, "done"); !slices.Equal(got, []string{"x finished"}) {
				t.Errorf("done = %q", got)
			}
			if got := tabNames(m); !slices.Equal(got, []string{"todo", "done"}) {
				t.Errorf("tabs = %q", got)
			}
			wantOn(t, m, "todo")
			if got := pointer(t, m); got != "todo" {
				t.Errorf("current = %s", got)
			}
		})
	}
}

// The line below the input shows the name htt will store, when it isn't
// what's typed.
func TestNewContext_PreviewsTheNameStored(t *testing.T) {
	cases := map[string]string{
		"weekend hacks!": "will be weekend_hacks_",
		"work ":          "will be work",
		"garden":         "",
		"done":           "", // refused on Enter, nothing to preview
		"日本":             "",
	}
	for name, want := range cases {
		t.Run(name, func(t *testing.T) {
			m := contextsModel(t, map[string][]string{"todo": {"first"}}, "todo")
			m = send(t, m, keyPress("c"))
			viewHas(t, m, "New context > ")

			m = send(t, m, typed(name)...)

			view := stripANSIForTest(m.View())
			if !strings.Contains(view, "New context > "+name) {
				t.Errorf("the input should show %q:\n%s", name, view)
			}
			switch {
			case want != "" && !regexp.MustCompile(`(?m)^  `+regexp.QuoteMeta(want)+` *$`).MatchString(view):
				t.Errorf("the preview should say %q:\n%s", want, view)
			case want == "" && strings.Contains(view, "will be"):
				t.Errorf("nothing to preview, but:\n%s", view)
			}
		})
	}
}

// Esc closes the input, and so does Enter on an empty one: nothing
// changes.
func TestNewContext_EscAndAnEmptyInputDoNothing(t *testing.T) {
	for _, keys := range [][]tea.Msg{
		append(typed("garden"), esc),
		{enter},
		append(typed("   "), enter),
	} {
		m := contextsModel(t, map[string][]string{"todo": {"first"}}, "todo")
		if m = send(t, m, keyPress("c")); m.input != inputContext || !m.textInput.Focused() {
			t.Fatalf("c didn't open the input for a context's name")
		}
		m = send(t, m, keys...)

		if m.input != inputClosed || m.textInput.Focused() {
			t.Errorf("the input is still open")
		}
		if m.status != "" {
			t.Errorf("status %q", m.status)
		}
		if got := files(t, m); !slices.Equal(got, []string{"todo"}) {
			t.Errorf("files = %q", got)
		}
		if got := tabNames(m); !slices.Equal(got, []string{"todo", "done"}) {
			t.Errorf("tabs = %q", got)
		}
		wantOn(t, m, "todo")
		if got := pointer(t, m); got != "todo" {
			t.Errorf("current = %s", got)
		}
		// The keys are the list's again.
		if m = send(t, m, keyPress("n")); m.input != inputAdd {
			t.Errorf("n didn't open the task input")
		}
	}
}

// Another htt busy with the files, or a data directory htt can't write:
// the status line says so, and the TUI and the input stay open with
// what was typed, to try again.
func TestNewContext_AFailureSaysSoAndStaysOpen(t *testing.T) {
	t.Run("busy", func(t *testing.T) {
		repo := storage.NewMemoryRepository()
		if err := repo.Save(&domain.Context{Name: "todo", Tasks: []*domain.Task{mustTask(t, "first")}}); err != nil {
			t.Fatal(err)
		}
		m := modelOn(t, repo, "todo")
		m.repo = busy{repo}

		m, cmd := newContext(t, m, "garden")

		if isQuit(cmd) {
			t.Fatal("the TUI quit")
		}
		if m.status != "Another htt is busy with your files; try again." {
			t.Errorf("status %q", m.status)
		}
		if m.input != inputContext || m.textInput.Value() != "garden" {
			t.Errorf("input %v holding %q", m.input, m.textInput.Value())
		}
		if names, _ := repo.ContextNames(); !slices.Equal(names, []string{"todo"}) {
			t.Errorf("contexts = %q", names)
		}
		if got := tabNames(m); !slices.Equal(got, []string{"todo", "done"}) {
			t.Errorf("tabs = %q", got)
		}
		wantOn(t, m, "todo")
	})
	t.Run("read-only", func(t *testing.T) {
		if os.Geteuid() == 0 {
			t.Skip("root writes whatever the mode")
		}
		if runtime.GOOS == "windows" {
			t.Skip("Windows has no read-only directories")
		}
		m := contextsModel(t, map[string][]string{"todo": {"first"}}, "todo")
		dir := filepath.Dir(m.repo.ContextPath("todo"))
		if err := os.Remove(filepath.Join(dir, ".htt.lock")); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(dir, 0o555); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })

		m, cmd := newContext(t, m, "garden")

		if isQuit(cmd) {
			t.Fatal("the TUI quit")
		}
		if !strings.Contains(m.status, "permission denied") || !strings.HasSuffix(m.status, "Nothing was saved.") {
			t.Errorf("status %q, want it to say what failed", m.status)
		}
		if m.input != inputContext || m.textInput.Value() != "garden" {
			t.Errorf("input %v holding %q", m.input, m.textInput.Value())
		}
		if got := files(t, m); !slices.Equal(got, []string{"todo"}) {
			t.Errorf("files = %q", got)
		}
		wantOn(t, m, "todo")
		if got := pointer(t, m); got != "todo" {
			t.Errorf("current = %s", got)
		}
	})
}

// The full keymap lists c; while the input is open, the help bar shows
// its keys, and not the task input's tag completion.
func TestNewContext_TheHelpShowsItsKeys(t *testing.T) {
	m := contextsModel(t, map[string][]string{"todo": {"first"}}, "todo")
	if view := stripANSIForTest(m.View()); strings.Contains(view, "new context") {
		t.Errorf("the short help bar shouldn't list c:\n%s", view)
	}
	m = send(t, m, keyPress("?"))
	if view := stripANSIForTest(m.View()); !regexp.MustCompile(`(^|\s)c\s+new context`).MatchString(view) {
		t.Errorf("the full keymap should list c, new context:\n%s", view)
	}

	m = send(t, m, keyPress("?"), keyPress("c"))
	view := stripANSIForTest(m.View())
	for _, want := range []string{"enter create", "esc cancel"} {
		if !strings.Contains(view, want) {
			t.Errorf("the help bar should show %q while typing a name:\n%s", want, view)
		}
	}
	if strings.Contains(view, "complete tag") {
		t.Errorf("a context's name has no tags to complete:\n%s", view)
	}
}
