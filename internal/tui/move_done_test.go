package tui

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bricef/htt/internal/domain"
	"github.com/bricef/htt/internal/storage"
	tea "github.com/charmbracelet/bubbletea"
)

// m with done does what x does on the task
// (docs/plans/complete/2026-12-07-move-to-done.md): it completes it, as
// x completes it, asking first about its open subtasks.

// dirState is everything in the directory of m's files: each entry by
// the name the directory lists (never a lookup in another case, which
// a case-insensitive file system answers), its mode, and a file's
// contents, the .bak files and the lock included.
func dirState(t *testing.T, m model) string {
	t.Helper()
	dir := filepath.Dir(m.repo.ContextPath("todo"))
	var b strings.Builder
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		fmt.Fprintf(&b, "== %s %s\n", filepath.ToSlash(rel), info.Mode())
		if d.Type().IsRegular() {
			content, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			b.Write(content)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return b.String()
}

// sameTUI checks two models are alike after the same keys: the files,
// the status line, the question, the input, the list and the screen.
func sameTUI(t *testing.T, label string, moved, did model) {
	t.Helper()
	if got, want := dirState(t, moved), dirState(t, did); got != want {
		t.Errorf("%s: the files after m:\n%s\nafter x:\n%s", label, got, want)
	}
	if moved.status != did.status {
		t.Errorf("%s: status after m %q, after x %q", label, moved.status, did.status)
	}
	if (moved.asking == nil) != (did.asking == nil) ||
		(moved.asking != nil && (moved.asking.index != did.asking.index || moved.asking.raw != did.asking.raw ||
			!slices.Equal(moved.asking.open, did.asking.open))) {
		t.Errorf("%s: the question after m %+v, after x %+v", label, moved.asking, did.asking)
	}
	if moved.input != inputClosed || moved.textInput.Focused() {
		t.Errorf("%s: the input is still open after m", label)
	}
	if got, want := rows(moved), rows(did); !slices.Equal(got, want) {
		t.Errorf("%s: the list after m:\n  %s\nafter x:\n  %s", label, strings.Join(got, "\n  "), strings.Join(want, "\n  "))
	}
	if got, want := stripANSIForTest(moved.View()), stripANSIForTest(did.View()); got != want {
		t.Errorf("%s: the screen after m:\n%s\nafter x:\n%s", label, got, want)
	}
}

// moveDoneSeed is the files the equivalence starts from.
var moveDoneSeed = map[string][]string{
	"todo": launch,
	"work": {"in work"},
	"done": {"x 2026-01-01 Old context:todo"},
}

// moveToDone is the keys m, name (done in some spelling), and Enter.
func moveToDone(name string) []tea.Msg {
	return append(append(typed("m"), typed(name)...), enter)
}

// A task with no open subtasks, a subtask, a line already completed and
// done in other spellings: m with done leaves the files, the status
// line, the list and the screen as x does.
func TestMoveToDone_IsX(t *testing.T) {
	cases := []struct {
		name, typed string
		row         int
		done        string // the end of the line x leaves last in done
	}{
		{"a task alone", "done", 4, "Pack the van context:todo"},
		{"a subtask", "done", 3, "Call three venues p:2 context:todo"},
		{"Done", "Done", 4, "Pack the van context:todo"},
		{"' DONE '", " DONE ", 4, "Pack the van context:todo"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			did := selectRow(t, contextsModel(t, moveDoneSeed, "todo"), c.row)
			moved := selectRow(t, contextsModel(t, moveDoneSeed, "todo"), c.row)

			did = keys(t, did, runes("x")...)
			moved = keys(t, moved, moveToDone(c.typed)...)

			sameTUI(t, c.name, moved, did)
			got := lines(t, did, "done")
			if last := got[len(got)-1]; !strings.HasPrefix(last, "x ") || !strings.HasSuffix(last, " "+c.done) {
				t.Errorf("done = %q, want the task completed last", got)
			}
		})
	}
}

// A task already completed moves into done as it is, as `htt todo move
// N done` moves it (Context.IntoDone): no question about its open
// subtasks, which stay; its line kept, context: added only when it has
// none; the status line says it moved, and the input closes. From the
// archive tab, a done task deleted there is restored as it was. x, by
// contrast, completes it again, as it always has.
func TestMoveToDone_ACompletedTaskMovesAsItIs(t *testing.T) {
	seed := map[string][]string{
		"todo":    {"x 2026-01-05 Plan id:1", "Book p:1", "Other", "x 2026-01-02 2026-01-01 Old context:work"},
		"archive": {"x 2026-01-02 Restored context:work archived-from:done deleted-on:2026-03-01"},
	}
	m := selectRow(t, contextsModel(t, seed, "todo"), 0)
	m = keys(t, m, moveToDone("done")...)
	if m.asking != nil {
		t.Fatalf("m with done asked about the subtasks of a task already completed: %q", m.status)
	}
	if m.status != `Moved "Plan" to done.` {
		t.Errorf("status %q", m.status)
	}
	if m.input != inputClosed {
		t.Errorf("the input is still open")
	}
	if got := lines(t, m, "done"); !slices.Equal(got, []string{"x 2026-01-05 Plan id:1 context:todo"}) {
		t.Errorf("done = %q", got)
	}
	if got := lines(t, m, "todo"); !slices.Equal(got, []string{"Book p:1", "Other", "x 2026-01-02 2026-01-01 Old context:work"}) {
		t.Errorf("todo = %q", got)
	}

	m = selectRow(t, m, 2)
	m = keys(t, m, moveToDone("Done")...)
	if got := lines(t, m, "done"); !slices.Equal(got, []string{"x 2026-01-05 Plan id:1 context:todo", "x 2026-01-02 2026-01-01 Old context:work"}) {
		t.Errorf("done = %q (status %q)", got, m.status)
	}

	a := selectRow(t, contextsModel(t, seed, "archive"), 0)
	a = keys(t, a, moveToDone("done")...)
	if got := lines(t, a, "done"); !slices.Equal(got, []string{"x 2026-01-02 Restored context:work archived-from:done deleted-on:2026-03-01"}) {
		t.Errorf("restored from the archive: done = %q (status %q)", got, a.status)
	}
	if got := lines(t, a, "archive"); len(got) != 0 {
		t.Errorf("archive = %q", got)
	}

	x := selectRow(t, contextsModel(t, seed, "todo"), 3)
	x = keys(t, x, runes("x")...)
	today := time.Now().Format("2006-01-02")
	if got := lines(t, x, "done"); !slices.Equal(got, []string{"x " + today + " 2026-01-01 Old context:todo"}) {
		t.Errorf("x: done = %q", got)
	}
}

// A task with open subtasks: m with done asks x's question, on the
// status line, and the next key answers it as it answers x's: x, A, or
// anything else (Esc too) cancelling.
func TestMoveToDone_AsksAsXDoes(t *testing.T) {
	answers := []struct {
		name   string
		key    tea.Msg
		status string
	}{
		{"x", keyPress("x"), "Completed task 0; its subtasks stay open."},
		{"A", keyPress("A"), "Completed task 0 and 3 open subtasks."},
		{"esc", esc, "Cancelled: nothing changed."},
		{"another key", keyPress("n"), "Cancelled: nothing changed."},
	}
	for _, a := range answers {
		t.Run(a.name, func(t *testing.T) {
			did := selectRow(t, contextsModel(t, moveDoneSeed, "todo"), 0)
			moved := selectRow(t, contextsModel(t, moveDoneSeed, "todo"), 0)

			did = keys(t, did, runes("x")...)
			moved = keys(t, moved, moveToDone("done")...)
			sameTUI(t, "asked", moved, did)
			if moved.asking == nil || !strings.HasPrefix(moved.status, "Task 0 has 3 open subtasks.") {
				t.Fatalf("m with done didn't ask: status %q", moved.status)
			}
			viewHas(t, moved, "[x] Mark it done, and leave the subtasks as they are.")

			did = keys(t, did, a.key)
			moved = keys(t, moved, a.key)
			sameTUI(t, "answered", moved, did)
			if moved.status != a.status {
				t.Errorf("status %q, want %q", moved.status, a.status)
			}
		})
	}
}

// The task the input was opened for is the one completed, found by its
// line when Enter is pressed, as m finds the task it moves: another htt
// putting a task above it moves it, and x's question is about it there.
func TestMoveToDone_FollowsTheTask(t *testing.T) {
	m := fileTreeModel(t, launch...)
	m = selectRow(t, m, 0)
	m = send(t, m, keyPress("m"))
	m = send(t, m, typed("done")...)
	if err := os.WriteFile(m.repo.ContextPath("todo"), []byte("(A) Zed\n"+strings.Join(launch, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	m = keys(t, m, enter)
	if m.asking == nil || m.asking.index != 1 || m.asking.raw != launch[0] {
		t.Fatalf("the question is %+v, want it about task 1, %q (status %q)", m.asking, launch[0], m.status)
	}
	m = keys(t, m, keyPress("A"))
	if got := lines(t, m, "todo"); !slices.Equal(got, []string{"(A) Zed", "Pack the van"}) {
		t.Errorf("todo = %q (status %q)", got, m.status)
	}
	if m.status != "Completed task 1 and 3 open subtasks." {
		t.Errorf("status %q", m.status)
	}
}

// The line below the input says Enter completes the task when the name
// typed is done's, in any spelling.
func TestMoveToDone_ThePreviewSaysItCompletes(t *testing.T) {
	for _, name := range []string{"done", "Done", " DONE "} {
		m := contextsModel(t, moveDoneSeed, "todo")
		m = send(t, m, keyPress("m"))
		m = send(t, m, typed(name)...)
		viewHas(t, m, "  completes the task, as x does")
	}
	m := contextsModel(t, map[string][]string{"todo": {"x 2026-01-02 Old", "Other"}}, "todo")
	m = selectRow(t, m, 0)
	m = send(t, m, keyPress("m"))
	m = send(t, m, typed("Done")...)
	viewHas(t, m, "  already completed; moves as it is")
}

// Another htt busy with the files: the status line says what x's says,
// and the input stays open with what was typed, to try again, as m's
// does after a failure.
func TestMoveToDone_AFailureStaysOpen(t *testing.T) {
	repo := storage.NewMemoryRepository()
	for name, raw := range map[string]string{"todo": "first", "work": "in work"} {
		if err := repo.Save(&domain.Context{Name: name, Tasks: []*domain.Task{mustTask(t, raw)}}); err != nil {
			t.Fatal(err)
		}
	}
	ctx, err := busy{repo}.Context("todo")
	if err != nil {
		t.Fatal(err)
	}
	did := Model(busy{repo}, ctx, Options{})
	moved := Model(busy{repo}, ctx, Options{})
	did.width, did.height, moved.width, moved.height = 100, 30, 100, 30

	did = send(t, did, keyPress("x"))
	moved, cmd := moveTo(t, moved, "done")

	if isQuit(cmd) {
		t.Fatal("the TUI quit")
	}
	if moved.status != did.status || moved.status != "Another htt is busy with your files; try again." {
		t.Errorf("status after m %q, after x %q", moved.status, did.status)
	}
	if moved.input != inputMove || moved.textInput.Value() != "done" {
		t.Errorf("input %v holding %q", moved.input, moved.textInput.Value())
	}
	if got := stored(t, repo, "todo"); !slices.Equal(got, []string{"first"}) {
		t.Errorf("todo = %q", got)
	}
}
