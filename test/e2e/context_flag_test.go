package e2e

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

// --context NAME (docs/plans/complete/2026-12-07-agent-friendly-cli.md):
// a todo command, or workon, acts on that context without switching
// the current context, the pointer the TUI and every other command
// follow. The name must be an existing context's, in any case.

// contextEnv has three contexts, todo current, its pointer written.
func contextEnv(t *testing.T) *env {
	t.Helper()
	e := newEnv(t)
	e.writeData("todo.txt", "todo's task\n")
	e.writeData("work.txt", "(B) review the PR +work\nupdate the runbook\nfile expenses id:1\nreceipts p:1\n")
	e.writeData("home.txt", "fix the sink\n")
	e.mustRun("todo", "context", "todo")
	return e
}

// assertStillTodo checks the current context is still todo: the
// pointer's file as it was, and htt todo context saying so.
func assertStillTodo(t *testing.T, e *env, pointer string) {
	t.Helper()
	assertEqual(t, "the pointer", e.readData("current-context"), pointer)
	assertEqual(t, "htt todo context", e.mustRun("todo", "context").stdout, "todo\n")
}

func TestContextFlag_ActsWithoutSwitching(t *testing.T) {
	e := contextEnv(t)
	pointer := e.readData("current-context")
	d := today()

	r := e.mustRun("todo", "show", "--context", "work")
	assertEqual(t, "show --context work", r.stdout,
		"\n  0 (B) review the PR +work\n  1 update the runbook\n  2 file expenses id:1\n  3   receipts p:1\n\n(work): 4 tasks\n")
	assertEqual(t, "todo --context work", e.mustRun("todo", "--context", "work").stdout, r.stdout)
	assertContains(t, "search --context work", e.mustRun("todo", "search", "--context", "work", "runbook").stdout, "  1 update the runbook\n")
	assertEqual(t, "random --context home", e.mustRun("todo", "random", "--context", "home").stdout, "fix the sink\n")

	e.mustRun("todo", "add", "--context", "work", "write the retro")
	e.mustRun("todo", "add", "--context", "work", "--under", "2", "--expect-parent", "file expenses id:1", "mileage")
	e.mustRun("todo", "do", "--context", "work", "1", "--expect", "update the runbook")
	e.mustRun("todo", "priority", "--context", "work", "0", "A")
	e.mustRun("todo", "move", "--context", "work", "3", "home", "--expect", "receipts p:1")
	assertEqual(t, "work.txt", e.readData("work.txt"),
		"(A) review the PR +work\nfile expenses id:1\n"+d+" mileage p:1\n"+d+" write the retro\n")
	assertEqual(t, "home.txt", e.readData("home.txt"), "fix the sink\nreceipts\n")
	assertContains(t, "done.txt", e.readData("done.txt"), " update the runbook context:work\n")
	assertEqual(t, "todo.txt", e.readData("todo.txt"), "todo's task\n")
	assertStillTodo(t, e, pointer)
}

// A name that isn't a context's is an error naming the fix, and makes
// nothing: no file, no context, the pointer as it was.
func TestContextFlag_AnUnknownNameMakesNothing(t *testing.T) {
	for _, tc := range []struct {
		args []string
		says string
	}{
		{[]string{"todo", "show", "--context", "wrok"}, `no context named "wrok"; htt todo context wrok makes one`},
		{[]string{"todo", "add", "--context", "wrok", "a task"}, `no context named "wrok"; htt todo context wrok makes one`},
		{[]string{"todo", "add", "--context", "my list", "a task"}, `no context named "my list"; htt todo context my_list makes one`},
		{[]string{"todo", "do", "0", "--context", "wrok"}, `no context named "wrok"`},
		{[]string{"todo", "status", "--context", "wrok"}, `no context named "wrok"`},
		{[]string{"workon", "0", "--context", "wrok"}, `no context named "wrok"`},
		{[]string{"todo", "show", "--context", "!!!"}, "no letter or digit"},
		{[]string{"todo", "show", "--context", " "}, "not empty"},
	} {
		t.Run(strings.Join(tc.args, " "), func(t *testing.T) {
			e := contextEnv(t)
			before := e.dataFiles()
			r := e.run(tc.args...)
			if r.exitCode == 0 {
				t.Errorf("exit 0, want an error\nstdout:\n%s", r.stdout)
			}
			assertContains(t, "stderr", r.stderr, tc.says)
			if after := e.dataFiles(); !maps.Equal(after, before) {
				t.Errorf("the data directory changed:\n got: %q\nwant: %q", after, before)
			}
		})
	}
}

// Names resolve as htt todo context resolves them: spaces around them
// and case don't count, so WORK is work, and no WORK.txt is made.
// The directory's own names are checked, not os.Stat, which on a
// case-insensitive file system (Windows, macOS) would find work.txt.
func TestContextFlag_AnyCase(t *testing.T) {
	e := contextEnv(t)
	assertContains(t, "show --context WORK", e.mustRun("todo", "show", "--context", "WORK").stdout, "(work): 4 tasks\n")
	e.mustRun("todo", "add", "--context", " Work ", "in any case")
	assertContains(t, "work.txt", e.readData("work.txt"), " in any case\n")
	if got := e.dataFilesNamed("work.txt"); !slices.Equal(got, []string{"work.txt"}) {
		t.Errorf("files named work.txt in any case: %q, want just work.txt", got)
	}
}

// done and archive are htt's own lists, in any case, as htt todo
// context done reads them; and the current context, which has no file
// until its first task, is a context.
func TestContextFlag_DoneArchiveAndTheCurrentContext(t *testing.T) {
	e := contextEnv(t)
	e.mustRun("todo", "do", "--context", "home", "0")
	e.mustRun("todo", "delete", "--context", "work", "1")
	for _, name := range []string{"done", "DONE"} {
		assertContains(t, "show --context "+name, e.mustRun("todo", "show", "--context", name).stdout, " fix the sink context:home\n\n(done): 1 tasks\n")
	}
	assertContains(t, "show --context archive", e.mustRun("todo", "show", "--context", "archive").stdout, "  0 update the runbook archived-from:work")

	fresh := newEnv(t)
	assertEqual(t, "a fresh install's todo", fresh.mustRun("todo", "show", "--context", "todo").stdout, "(todo): Context is empty.\n")
}

// Where --context makes no sense, it's refused, saying why, and nothing
// changes: todo context shows or switches the current context itself,
// add-to names its context, edit-done and edit-archive open their files.
func TestContextFlag_RefusedWhereItMakesNoSense(t *testing.T) {
	for _, tc := range []struct {
		args []string
		says string
	}{
		{[]string{"todo", "context", "--context", "work"}, "todo context"},
		{[]string{"todo", "context", "home", "--context", "work"}, "todo context"},
		{[]string{"todo", "add-to", "home", "--context", "work", "a task"}, "htt todo add --context"},
		{[]string{"todo", "edit-done", "--context", "work"}, "edit-done"},
		{[]string{"todo", "edit-archive", "--context", "work"}, "edit-archive"},
	} {
		t.Run(strings.Join(tc.args, " "), func(t *testing.T) {
			e := contextEnv(t)
			e.extraEnv = []string{"EDITOR=", "VISUAL="}
			before := e.dataFiles()
			r := e.run(tc.args...)
			if r.exitCode == 0 {
				t.Errorf("exit 0, want a refusal\nstdout:\n%s", r.stdout)
			}
			assertContains(t, "stderr", r.stderr, "--context")
			assertContains(t, "stderr", r.stderr, tc.says)
			if after := e.dataFiles(); !maps.Equal(after, before) {
				t.Errorf("the data directory changed:\n got: %q\nwant: %q", after, before)
			}
		})
	}
}

// todo status --context X: the contexts, and the current context, the
// pointer, as always; then which context it shows, and its tasks.
func TestContextFlag_Status(t *testing.T) {
	e := contextEnv(t)
	assertEqual(t, "status --context home", e.mustRun("todo", "status", "--context", "home").stdout,
		"Available Contexts: home todo work \nCurrent Context: todo\nShowing Context: home\n\n  0 fix the sink\n\n(home): 1 tasks\n")
}

// workon --context logs that context's task.
func TestContextFlag_Workon(t *testing.T) {
	e := contextEnv(t)
	pointer := e.readData("current-context")
	e.mustRun("workon", "--context", "work", "0", "--expect", "(B) review the PR +work")
	assertContains(t, "the time log", e.mustRun("log", "show").stdout, "(B) review the PR +work ts:")
	assertStillTodo(t, e, pointer)
}

// - is down after --context and its value too, as after todo.
func TestContextFlag_MinusIsStillDown(t *testing.T) {
	e := contextEnv(t)
	e.mustRun("todo", "--context", "work", "-", "0", "--expect", "(B) review the PR +work")
	e.mustRun("todo", "--context=work", "-", "1", "--expect", "update the runbook")
	assertEqual(t, "work.txt", e.readData("work.txt"), "(C) review the PR +work\nupdate the runbook\nfile expenses id:1\nreceipts p:1\n")
}
