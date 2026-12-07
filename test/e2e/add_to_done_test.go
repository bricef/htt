package e2e

import (
	"path/filepath"
	"strings"
	"testing"
)

// `htt todo add-to done` adds the task completed
// (docs/plans/complete/2026-12-07-move-to-done.md).

// add-to done adds the task completed, as if added to the current
// context and completed at once: completed and created today, annotated
// with the current context, whose file is left alone.
func TestAddToDone_AddsTheTaskCompleted(t *testing.T) {
	d := today()
	e := newEnv(t)

	r := e.mustRun("todo", "add-to", "done", "call the bank")
	assertEqual(t, "stdout", r.stdout, "Completed: x "+d+" "+d+" call the bank context:todo\n")
	assertEqual(t, "done.txt", e.readData("done.txt"), "x "+d+" "+d+" call the bank context:todo\n")
	if got := e.dataFilesNamed("todo.txt"); len(got) != 0 {
		t.Errorf("the current context's file was made: %q", got)
	}

	e.writeData("work.txt", "in work\n")
	e.mustRun("todo", "context", "work")
	r = e.mustRun("todo", "add-to", " DONE ", "--due", "2026-12-10", "(B) 2026-12-01 write the letter +money")
	assertEqual(t, "stdout", r.stdout,
		"Completed: x (B) "+d+" 2026-12-01 write the letter +money due:2026-12-10 context:work\n")
	assertEqual(t, "work.txt", e.readData("work.txt"), "in work\n")
	assertEqual(t, "done.txt", e.readData("done.txt"),
		"x "+d+" "+d+" call the bank context:todo\n"+
			"x (B) "+d+" 2026-12-01 write the letter +money due:2026-12-10 context:work\n")
}

// A task typed already completed is added as it is, rather than
// completed again: its dates and annotations kept, and context:, naming
// the current context, added only when it has none. add-to says it
// added it.
func TestAddToDone_ACompletedTaskGoesAsItIs(t *testing.T) {
	e := newEnv(t)
	r := e.mustRun("todo", "add-to", "done", "x 2026-01-02 2026-01-01 paid the rent")
	assertEqual(t, "stdout", r.stdout, "Added: x 2026-01-02 2026-01-01 paid the rent context:todo to done\n")
	r = e.mustRun("todo", "add-to", "done", "--", "x 2026-01-03 called home context:home")
	assertEqual(t, "stdout", r.stdout, "Added: x 2026-01-03 called home context:home to done\n")
	assertEqual(t, "done.txt", e.readData("done.txt"),
		"x 2026-01-02 2026-01-01 paid the rent context:todo\nx 2026-01-03 called home context:home\n")
	if got := e.dataFilesNamed("todo.txt"); len(got) != 0 {
		t.Errorf("the current context's file was made: %q", got)
	}
}

// add-to done with --under is refused, as it was (the done file holds
// no subtasks); so is add-to done with the done file as the current
// context, which no task was done in.
func TestAddToDone_Refusals(t *testing.T) {
	cases := []struct {
		name, current string
		args          []string
		stderr        string
	}{
		{"--under", "todo", []string{"todo", "add-to", "done", "--under", "0", "draft it"},
			"❌ add subtask of task 0 to done: the done file and the archive don't hold subtasks\n"},
		{"done current", "done", []string{"todo", "add-to", "done", "call the bank"},
			"❌ add task to done: the current context is done, and a task completed is annotated with the context it was done in: switch to that context first\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := newEnv(t)
			e.writeData("todo.txt", "Plan\n")
			e.writeData("done.txt", "x 2026-01-02 Old context:todo\n")
			e.mustRun("todo", "context", c.current)
			before := e.dataState(lockFile)
			r := e.run(c.args...)
			assertEqual(t, "stderr", r.stderr, c.stderr)
			if r.exitCode == 0 {
				t.Error("exit 0")
			}
			if after := e.dataState(lockFile); after != before {
				t.Errorf("the data directory changed:\n%s", after)
			}
		})
	}
}

// A task typed with a date htt can't read warns as add-to done writes
// it, as add-to warns about a task it adds to a context: the warning
// names the done file and the line the task went to. Fine dates say
// nothing.
func TestAddToDone_WarnsAboutTheDatesTyped(t *testing.T) {
	d := today()
	e := newEnv(t)
	// The task is appended, the blank line kept: it's on line 4.
	e.writeData("done.txt", "x 2026-01-02 Old context:todo\n\nx 2026-01-03 Older context:todo\n")
	done := filepath.Join(e.dataDir, "done.txt")

	r := e.mustRun("todo", "add-to", "done", "pay rent due:2026-02-30")
	assertEqual(t, "stdout", r.stdout, "Completed: x "+d+" "+d+" pay rent due:2026-02-30 context:todo\n")
	assertEqual(t, "stderr", r.stderr,
		"warning: "+done+":4: due:2026-02-30 isn't a real date, so the task has no due date\n")
	assertEqual(t, "done.txt", e.readData("done.txt"), "x 2026-01-02 Old context:todo\n\nx 2026-01-03 Older context:todo\n"+
		"x "+d+" "+d+" pay rent due:2026-02-30 context:todo\n")

	// The same task again: the line it went to is the last.
	r = e.mustRun("todo", "add-to", "done", "pay rent due:2026-02-30")
	assertEqual(t, "again: stderr", r.stderr,
		"warning: "+done+":5: due:2026-02-30 isn't a real date, so the task has no due date\n")

	r = e.mustRun("todo", "add-to", "done", "renew passport due:2026-12-01")
	assertEqual(t, "a fine task: stderr", r.stderr, "")
}

// add-to's help says what adding to done does.
func TestAddToDone_Help(t *testing.T) {
	e := newEnv(t)
	help := e.mustRun("todo", "add-to", "--help").stdout
	for _, want := range []string{"completed", "context:", "already completed goes as it is"} {
		if !strings.Contains(help, want) {
			t.Errorf("add-to's help should say %q:\n%s", want, help)
		}
	}
}
