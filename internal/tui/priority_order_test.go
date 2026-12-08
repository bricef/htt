package tui

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/bricef/htt/internal/editor"
	tea "github.com/charmbracelet/bubbletea"
)

// Every list in priority order (docs/design/subtasks.md, "Order in the
// file"), on files: an action that moves a task in the list leaves the
// cursor on the task acted on, wherever it went.

// on checks the task under the cursor: its line, and its number, which
// is its row in a list with nothing folded or searched.
func on(t *testing.T, label string, m model, raw string, index int) {
	t.Helper()
	it, ok := m.selectedTask()
	if !ok || it.task.Raw != raw || it.index != index || m.list.Index() != index {
		t.Errorf("%s: the cursor is on row %d, task %d %q; want task %d %q", label, m.list.Index(), it.index, it.task.Raw, index, raw)
	}
}

// A task added with n (or a) is selected where it lands: the (A) task
// at the top, a (B) task after the (B) tasks there already.
func TestPriorityOrder_AddingSelectsTheNewTaskWhereItLands(t *testing.T) {
	for _, key := range []string{"n", "a"} {
		t.Run(key, func(t *testing.T) {
			m := fileTreeModel(t, "(B) b", "c", "d")
			m = selectRow(t, m, 2)
			m = keys(t, m, append(runes(key+"(A) urgent"), enter)...)
			on(t, "after adding (A) urgent", m, "(A) 2026-05-16 urgent", 0)
			if got, want := lines(t, m, "todo"), []string{"(A) 2026-05-16 urgent", "(B) b", "c", "d"}; !slices.Equal(got, want) {
				t.Errorf("todo: %q, want %q", got, want)
			}
			wantRows(t, "the list", m,
				">    0 (A) 2026-05-16 urgent",
				"     1 (B) b",
				"     2 c",
				"     3 d",
			)

			m = keys(t, m, append(runes(key+"(B) another"), enter)...)
			on(t, "after adding (B) another", m, "(B) 2026-05-16 another", 2)
		})
	}
}

// + and - move a top-level task among the top-level tasks, its subtasks
// with it, and the cursor goes with it.
func TestPriorityOrder_PriorityKeysFollowTheTask(t *testing.T) {
	m := fileTreeModel(t, "(A) a", "(B) b", "c", "d id:1", "sub p:1")
	m = selectRow(t, m, 3)
	for _, step := range []struct {
		key   string
		raw   string
		index int
	}{
		{"+", "(C) d id:1", 2},
		{"+", "(B) d id:1", 2},
		{"+", "(A) d id:1", 1},
		{"-", "(B) d id:1", 1},
		{"-", "(C) d id:1", 2},
		{"-", "d id:1", 2},
	} {
		m = keys(t, m, runes(step.key)...)
		on(t, "after "+step.key, m, step.raw, step.index)
	}
	m = keys(t, m, runes("+++")...)
	wantRows(t, "d raised to (A)", m,
		"     0 (A) a",
		">    1 (A) d id:1",
		"     2   sub p:1",
		"     3 (B) b",
		"     4 c",
	)
}

// An edit that changes a task's priority moves it; the cursor goes with
// it.
func TestPriorityOrder_AnEditFollowsTheTask(t *testing.T) {
	m := fileTreeModel(t, "(A) a", "b", "c")
	m = selectRow(t, m, 2)
	m = keys(t, m, runes("e")...)
	m = keys(t, m, tea.KeyMsg{Type: tea.KeyHome})
	m = keys(t, m, append(runes("(A) "), enter)...)
	on(t, "after the edit", m, "(A) c", 1)
	if got, want := lines(t, m, "todo"), []string{"(A) a", "(A) c", "b"}; !slices.Equal(got, want) {
		t.Errorf("todo: %q, want %q", got, want)
	}
}

// Editing the file (f): the list reloaded, in priority order, the
// cursor on the task it was on, by its line; on its row when the editor
// changed that task.
func TestPriorityOrder_EditingTheFileFollowsTheTask(t *testing.T) {
	finish := func(t *testing.T, m model) model {
		t.Helper()
		next, cmd := m.Update(editorFinishedMsg{editor: editor.Editor{Var: "EDITOR", Value: "vi"}})
		if isQuit(cmd) {
			t.Fatal("the TUI quit after the editor")
		}
		return asModel(t, next)
	}
	m := fileTreeModel(t, "(A) a", "b", "c")
	m = selectRow(t, m, 2)
	if err := os.WriteFile(m.repo.ContextPath("todo"), []byte("c\n(A) a\n(B) new\n(C) newer\nb\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	m = finish(t, m)
	if got, want := shownLines(m), []string{"(A) a", "(B) new", "(C) newer", "c", "b"}; !slices.Equal(got, want) {
		t.Errorf("the list shows %q, want %q", got, want)
	}
	on(t, "after the editor", m, "c", 3)

	// The task selected changed in the editor: the cursor stays on its
	// row.
	if err := os.WriteFile(m.repo.ContextPath("todo"), []byte("(A) a\n(B) new\n(C) newer\nc edited\nb\n(A) top\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	m = finish(t, m)
	on(t, "after editing the task selected", m, "(C) newer", 3)
}

// A reload by the watch of a file left out of order shows it in
// priority order, the cursor on the task it was on.
func TestPriorityOrder_AReloadShowsAFileOutOfOrderInOrder(t *testing.T) {
	m := fileTreeModel(t, "(A) a", "b", "c")
	m = selectRow(t, m, 2)
	edited := "c\nb\n(B) new\n(A) a\n(C) newer id:1\nsub p:1\n"
	if err := os.WriteFile(m.repo.ContextPath("todo"), []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}
	m = look(t, m)
	wantRows(t, "reloaded", m,
		"     0 (A) a",
		"     1 (B) new",
		"     2 (C) newer id:1",
		"     3   sub p:1",
		">    4 c",
		"     5 b",
	)
	on(t, "after the reload", m, "c", 4)
	if got, _ := os.ReadFile(m.repo.ContextPath("todo")); strings.ReplaceAll(string(got), "\r\n", "\n") != edited {
		t.Errorf("the reload wrote the file: %q", got)
	}
}
